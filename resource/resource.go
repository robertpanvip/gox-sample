// Package resource 提供应用侧的统一资源协议 res://。
//
// 业务侧统一用 res://<namespace>/<path> 引用本地资源，协议层解析为本地绝对路径，
// 直接喂给现有链路：Go 侧 imgutil.Resolve / icon.Resolve 用 os.Open / os.ReadFile，
// Rust 侧 image.rs / svg_pick.rs 用 fs::read——都接受本地路径，因此不改 gox-core、
// 不改任何后端、不改场景树协议。
//
// 用法：
//
//	// 启动期把命名空间挂载到本地目录
//	resource.MustMount("icons", "./assets/icons")
//	resource.MustMount("imgs",  "./assets/imgs")
//
//	// 业务侧只写逻辑引用，协议层展开为绝对路径
//	widgets.Icon(scene.Props{"src": resource.Src("res://icons/house.svg")})
//	widgets.Img(scene.Props{"src": resource.Src("res://imgs/logo.png")})
//
// 设计要点：
//   - src 既是定位符又是内容，应用侧没有统一资源对象；本包只做「协议 → 路径」
//     解析，不缓存字节、不引入 Resource 对象，避免与后端各自的缓存打架；
//   - 挂载目录在 Mount 时就地转为绝对路径，进程 cwd 后续变化不影响已挂载引用；
//   - 路径穿越防护：解析结果必须落在挂载目录内，否则拒绝；
//   - 非 res:// 字符串原样透传，便于与 data URI / http / 裸路径混用。
package resource

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Scheme 是资源协议前缀。命名空间与路径都跟在它后面。
const Scheme = "res://"

var (
	mu     sync.RWMutex
	mounts = map[string]string{} // namespace → 绝对路径根目录
)

// Mount 把 namespace 挂载到本地目录。dir 可为相对路径（相对调用时 cwd）或绝对路径，
// 统一解析为绝对路径；目录必须存在且确实是目录。重复挂载同一 namespace 会覆盖。
// namespace 大小写不敏感，不能含路径分隔符。
func Mount(namespace, dir string) error {
	ns := strings.ToLower(strings.TrimSpace(namespace))
	if ns == "" {
		return fmt.Errorf("resource: 空 namespace")
	}
	if strings.ContainsAny(ns, "/\\") {
		return fmt.Errorf("resource: namespace 不能含路径分隔符: %q", namespace)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("resource: 目录 %q 转绝对路径: %w", dir, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("resource: 目录 %q 不可访问: %w", abs, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("resource: %q 不是目录", abs)
	}
	mu.Lock()
	mounts[ns] = abs
	mu.Unlock()
	return nil
}

// MustMount 同 Mount，失败时 panic。仅供应用启动期配置使用。
func MustMount(namespace, dir string) {
	if err := Mount(namespace, dir); err != nil {
		panic(err)
	}
}

// Unmount 移除 namespace 挂载。不存在时静默返回。
func Unmount(namespace string) {
	ns := strings.ToLower(strings.TrimSpace(namespace))
	mu.Lock()
	delete(mounts, ns)
	mu.Unlock()
}

// Reset 清空所有挂载（测试用）。
func Reset() {
	mu.Lock()
	mounts = map[string]string{}
	mu.Unlock()
}

// URL 由 namespace 与相对路径拼出 res:// URI。namespace 不做大小写转换。
func URL(namespace, path string) string {
	return Scheme + strings.TrimSpace(namespace) + "/" + strings.TrimLeft(strings.ReplaceAll(path, "\\", "/"), "/")
}

// parse 把 res:// URI 拆成 namespace 与相对路径。
// 返回 ok=false 表示非本协议字符串（调用方应原样透传）。
func parse(ref string) (ns, rel string, ok bool, err error) {
	if len(ref) < len(Scheme) || !strings.EqualFold(ref[:len(Scheme)], Scheme) {
		return "", "", false, nil
	}
	rest := strings.ReplaceAll(ref[len(Scheme):], "\\", "/") // 反斜杠归一
	rest = strings.TrimLeft(rest, "/")
	i := strings.IndexByte(rest, '/')
	if i <= 0 {
		return "", "", true, fmt.Errorf("resource: 缺 namespace 或路径: %q", ref)
	}
	ns, rel = strings.ToLower(rest[:i]), rest[i+1:]
	if rel == "" {
		return "", "", true, fmt.Errorf("resource: 空路径: %q", ref)
	}
	return ns, rel, true, nil
}

// Resolve 把 res:// URI 展开为本地绝对路径。
// 非 res:// 字符串原样返回（透传）；未挂载的 namespace、含 .. 越界的路径返回错误。
func Resolve(ref string) (string, error) {
	ns, rel, ok, err := parse(ref)
	if err != nil {
		return "", err
	}
	if !ok {
		return ref, nil
	}
	mu.RLock()
	base, found := mounts[ns]
	mu.RUnlock()
	if !found {
		return "", fmt.Errorf("resource: namespace %q 未挂载", ns)
	}
	abs, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(rel)))
	if err != nil {
		return "", fmt.Errorf("resource: 解析 %q: %w", ref, err)
	}
	// 穿越防护：解析结果必须仍在挂载根目录内。
	if r, e := filepath.Rel(base, abs); e != nil || r == ".." || strings.HasPrefix(r, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("resource: 路径穿越被拒绝: %q", ref)
	}
	return abs, nil
}

// Src 是 Resolve 的宽松版：res:// 且解析成功返回绝对路径，其余情况返回原串。
// 适合直接写进 Props["src"]——坏引用由下游安全降级为空图，不影响整棵树构建。
func Src(ref string) string {
	abs, err := Resolve(ref)
	if err != nil {
		return ref
	}
	return abs
}

// Read 读取 res:// 引用的字节。非 res:// 字符串按本地路径读取（与 Resolve 透传一致）。
func Read(ref string) ([]byte, error) {
	p, err := Resolve(ref)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// Open 打开 res:// 引用的文件。调用方负责关闭。
func Open(ref string) (io.ReadCloser, error) {
	p, err := Resolve(ref)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// Exists 判断 res:// 引用对应的文件是否存在且不是目录。
// 非 res:// 字符串按本地路径判断。
func Exists(ref string) bool {
	p, err := Resolve(ref)
	if err != nil {
		return false
	}
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
