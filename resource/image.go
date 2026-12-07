// Image 是应用侧的图片资源对象，语义对齐 Web 的 HTMLImageElement：
// 加载一次后，原始字节与解码结果驻留内存缓存，后续同名引用直接复用，
// 不必每帧/每次重建组件都重新读盘、解码。
//
// 与 Web 的关键对应：
//
//	new Image() + img.src = url  →  resource.LoadImage("res://imgs/logo.png")
//	img.complete                 →  img.Ready()
//	img.naturalWidth             →  img.Decoded().Bounds().Dx()（位图）
//	img.src（浏览器缓存后 URL）   →  img.Src()（data URI，三端通吃）
//	img.onload / img.onerror     →  resource.LoadImageAsync(...) / img.OnLoad(...)
//
// 设计要点：
//   - LoadImage 同步加载，返回即就绪或带错误；异步 onload/onerror 见 async.go；
//   - Src() 输出 data:image/...;base64,... —— Rust image.rs / svg_pick.rs 与
//     Web DOM 都直接接受，避免本地绝对路径在 wasm 端不可达；
//   - 缓存按「展开后的引用」做 key，res:// 与裸路径指向同一文件只缓存一份；
//   - LRU 容量上限（默认 128 张）+ 失败负缓存 + 并发单飞（同 key 只加载一次）；
//   - 只依赖 Go 标准库，不缓存 Pixmap（那是后端职责），避免双份解码像素。
package resource

import (
	"bytes"
	"container/list"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "image/gif"  // 注册 GIF 解码器
	_ "image/jpeg" // 注册 JPEG 解码器
	_ "image/png"  // 注册 PNG 解码器
)

const (
	// DefaultCacheCap 是内存缓存默认容量（图片张数）。
	DefaultCacheCap = 128
	// defaultHTTPTimeout 是远程图片拉取超时。
	defaultHTTPTimeout = 10 * time.Second
	// maxImageBytes 是单张图片字节上限，防超大图撑爆缓存。
	maxImageBytes = 32 << 20 // 32 MiB
)

// Image 是已加载的图片资源。零值不可用，须经 LoadImage 获得。
type Image struct {
	ref     string      // 原始引用
	key     string      // 缓存键（展开后）
	mime    string      // MIME 类型
	data    []byte      // 原始字节（缓存持有）
	src     string      // data URI（构造时算一次，避免重复 base64）
	decoded image.Image // Go 侧解码位图；SVG 为 nil
	err     error       // 加载失败原因；非 nil 时其它字段无意义
}

// Ref 返回业务侧传入的原始引用。
func (im *Image) Ref() string { return im.ref }

// Src 返回可直接喂给 widgets.Img 的 data URI；加载失败时返回空串（安全降级为空图）。
func (im *Image) Src() string { return im.src }

// Data 返回原始字节的副本（调用方可安全修改）。失败时返回 nil。
func (im *Image) Data() []byte {
	if im.err != nil || len(im.data) == 0 {
		return nil
	}
	out := make([]byte, len(im.data))
	copy(out, im.data)
	return out
}

// Decoded 返回 Go 侧解码后的位图；SVG 或不支持的格式返回 nil。
func (im *Image) Decoded() image.Image { return im.decoded }

// MIME 返回图片的 MIME 类型（如 image/png、image/svg+xml）。
func (im *Image) MIME() string { return im.mime }

// Ready 表示加载成功。
func (im *Image) Ready() bool { return im.err == nil }

// Err 返回加载失败原因；成功时为 nil。
func (im *Image) Err() error { return im.err }

// Stats 是缓存统计快照。
type Stats struct {
	Entries   int    // 当前缓存条目数（含失败负缓存）
	Capacity  int    // 容量上限
	Bytes     uint64 // 缓存字节数（不含失败项）
	Hits      uint64 // 缓存命中次数
	Misses    uint64 // 缓存未命中（触发加载）次数
	Evictions uint64 // LRU 淘汰次数
}

var (
	cacheMu    sync.Mutex
	lru        = list.New()
	index      = map[string]*list.Element{}
	inflight   = map[string]*loadCall{}
	cacheCap   = DefaultCacheCap
	cachedByte uint64

	hits      atomic.Uint64
	misses    atomic.Uint64
	evictions atomic.Uint64
)

type cacheItem struct {
	key string
	img *Image
}

type loadCall struct {
	done chan struct{}
	img  *Image
}

// LoadImage 同步加载图片引用，返回就绪的 Image（成功或带错误）。
// 同一引用并发调用只加载一次（单飞）；命中缓存直接复用，不重新读盘/解码。
// 支持 res:// 协议、裸本地路径、data URI、http(s) URL —— 与 imgutil 的 src 语义一致。
func LoadImage(ref string) *Image {
	key, resErr := Resolve(ref) // res:// → 绝对路径；其余透传
	if resErr != nil {
		key = ref
	}

	// 1) 快速命中
	cacheMu.Lock()
	if e, ok := index[key]; ok {
		lru.MoveToFront(e)
		hits.Add(1)
		img := e.Value.(*cacheItem).img
		cacheMu.Unlock()
		return img
	}
	// 2) 并发单飞：等待同 key 的加载完成
	if call, ok := inflight[key]; ok {
		cacheMu.Unlock()
		<-call.done
		return call.img
	}
	call := &loadCall{done: make(chan struct{})}
	inflight[key] = call
	misses.Add(1)
	cacheMu.Unlock()

	// 3) 缓存外加载（不持锁，避免慢 I/O 阻塞其它 key）
	img := doLoad(ref, key, resErr)

	// 4) 写缓存 + LRU 淘汰 + 唤醒等待者
	cacheMu.Lock()
	e := lru.PushFront(&cacheItem{key: key, img: img})
	index[key] = e
	cachedByte += uint64(len(img.data))
	for lru.Len() > cacheCap {
		tail := lru.Back()
		lru.Remove(tail)
		old := tail.Value.(*cacheItem)
		delete(index, old.key)
		cachedByte -= uint64(len(old.img.data))
		evictions.Add(1)
	}
	delete(inflight, key)
	call.img = img
	close(call.done)
	cacheMu.Unlock()
	return img
}

// MustLoadImage 同 LoadImage，但加载失败时 panic。用于启动期必需资源。
func MustLoadImage(ref string) *Image {
	img := LoadImage(ref)
	if img.err != nil {
		panic(img.err)
	}
	return img
}

// doLoad 执行真正的字节读取与解码。resErr 非 nil 时直接产出失败 Image（负缓存）。
func doLoad(ref, key string, resErr error) *Image {
	im := &Image{ref: ref, key: key}
	if resErr != nil {
		im.err = fmt.Errorf("resource: 解析 %q: %w", ref, resErr)
		return im
	}
	data, mime, err := loadBytes(ref, key)
	if err != nil {
		im.err = err
		return im
	}
	im.data = data
	im.mime = mime
	im.src = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	// SVG 无 Go 标准库解码器；字节与 data URI 仍可用，交后端栅格化。
	if mime != "image/svg+xml" {
		decoded, _, decErr := image.Decode(bytes.NewReader(data))
		if decErr == nil {
			im.decoded = decoded
		}
		// 解码失败不判整体失败：字节仍可喂给后端（如 WebP 等其它后端可解的格式）。
	}
	return im
}

// loadBytes 读取图片原始字节并推断 MIME。
func loadBytes(ref, key string) ([]byte, string, error) {
	lower := strings.ToLower(ref)
	switch {
	case strings.HasPrefix(lower, "data:"):
		return decodeDataURI(ref)
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		client := &http.Client{Timeout: defaultHTTPTimeout}
		resp, err := client.Get(ref)
		if err != nil {
			return nil, "", fmt.Errorf("resource: 拉取 %q: %w", ref, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, "", fmt.Errorf("resource: %q 返回 HTTP %d", ref, resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
		if err != nil {
			return nil, "", fmt.Errorf("resource: 读取 %q: %w", ref, err)
		}
		if len(data) > maxImageBytes {
			return nil, "", fmt.Errorf("resource: %q 超过 %d 字节上限", ref, maxImageBytes)
		}
		return data, sniffMIME(ref, resp.Header.Get("Content-Type"), data), nil
	default:
		data, err := os.ReadFile(key)
		if err != nil {
			return nil, "", fmt.Errorf("resource: 读取 %q: %w", key, err)
		}
		if len(data) > maxImageBytes {
			return nil, "", fmt.Errorf("resource: %q 超过 %d 字节上限", key, maxImageBytes)
		}
		return data, sniffMIME(key, "", data), nil
	}
}

// sniffMIME 按扩展名 → 响应头 → 内容嗅探的顺序推断 MIME。
func sniffMIME(name, header string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".bmp":
		return "image/bmp"
	}
	if header != "" && strings.HasPrefix(header, "image/") {
		return strings.TrimSpace(strings.SplitN(header, ";", 2)[0])
	}
	if ct := http.DetectContentType(data); !strings.HasPrefix(ct, "text/plain") && !strings.HasPrefix(ct, "text/xml") {
		return ct
	}
	// 无扩展名 SVG（如 data URI）兜底嗅探。
	if i := bytes.Index(bytes.ToLower(data), []byte("<svg")); i >= 0 && i < 512 {
		return "image/svg+xml"
	}
	return "application/octet-stream"
}

// decodeDataURI 解析 data:[<mime>][;base64],<payload>。
func decodeDataURI(uri string) ([]byte, string, error) {
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, "", fmt.Errorf("resource: 非法 data URI（缺逗号）")
	}
	meta, payload := uri[5:comma], uri[comma+1:]
	mime := strings.TrimSpace(strings.SplitN(meta, ";", 2)[0])
	if mime == "" {
		mime = "application/octet-stream"
	}
	var (
		data []byte
		err  error
	)
	if strings.Contains(strings.ToLower(meta), "base64") {
		data, err = base64.StdEncoding.DecodeString(strings.TrimSpace(payload))
		if err != nil {
			return nil, "", fmt.Errorf("resource: data URI base64 解码: %w", err)
		}
	} else {
		decoded, uerr := url.QueryUnescape(payload)
		if uerr != nil {
			return nil, "", fmt.Errorf("resource: data URI 解码: %w", uerr)
		}
		data = []byte(decoded)
	}
	if mime == "application/octet-stream" {
		mime = sniffMIME("", "", data)
	}
	return data, mime, nil
}

// CacheStats 返回缓存统计快照。
func CacheStats() Stats {
	cacheMu.Lock()
	capNow, entries, by := cacheCap, lru.Len(), cachedByte
	cacheMu.Unlock()
	return Stats{
		Entries:   entries,
		Capacity:  capNow,
		Bytes:     by,
		Hits:      hits.Load(),
		Misses:    misses.Load(),
		Evictions: evictions.Load(),
	}
}

// Evict 让引用对应的缓存项失效。返回是否命中并移除。
func Evict(ref string) bool {
	key, err := Resolve(ref)
	if err != nil {
		key = ref
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	e, ok := index[key]
	if !ok {
		return false
	}
	lru.Remove(e)
	delete(index, key)
	cachedByte -= uint64(len(e.Value.(*cacheItem).img.data))
	return true
}

// ClearCache 清空所有缓存项（不含正在加载中的项——它们完成后仍会入缓存）。
func ClearCache() {
	cacheMu.Lock()
	lru.Init()
	index = map[string]*list.Element{}
	cachedByte = 0
	cacheMu.Unlock()
}

// Reload 强制重新加载引用（先失效缓存，等待可能存在的并发加载结束后再失效一次）。
func Reload(ref string) *Image {
	Evict(ref)
	key, err := Resolve(ref)
	if err != nil {
		key = ref
	}
	cacheMu.Lock()
	call, busy := inflight[key]
	cacheMu.Unlock()
	if busy {
		<-call.done
		Evict(ref)
	}
	return LoadImage(ref)
}

// SetCacheCap 调整缓存容量（<1 时按 1 处理），超出部分立即按 LRU 淘汰。
func SetCacheCap(n int) {
	if n < 1 {
		n = 1
	}
	cacheMu.Lock()
	cacheCap = n
	for lru.Len() > cacheCap {
		tail := lru.Back()
		lru.Remove(tail)
		old := tail.Value.(*cacheItem)
		delete(index, old.key)
		cachedByte -= uint64(len(old.img.data))
		evictions.Add(1)
	}
	cacheMu.Unlock()
}
