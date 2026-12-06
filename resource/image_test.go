package resource

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// pngBytes 生成 w×h 的实色 PNG。
func pngBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, im, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const svgSource = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M2 2 L22 22" stroke="currentColor" stroke-width="2"/></svg>`

func setupImageDir(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadImageBasic(t *testing.T) {
	Reset()
	ClearCache()
	png := pngBytes(t, 3, 2, color.RGBA{255, 0, 0, 255})
	dir := setupImageDir(t, map[string][]byte{"logo.png": png, "pic.jpg": jpegBytes(t, 4, 4), "icon.svg": []byte(svgSource)})
	MustMount("imgs", dir)

	cases := []struct {
		ref      string
		mime     string
		decoded  bool
		wantDims image.Point
	}{
		{"res://imgs/logo.png", "image/png", true, image.Pt(3, 2)},
		{"res://imgs/pic.jpg", "image/jpeg", true, image.Pt(4, 4)},
		{"res://imgs/icon.svg", "image/svg+xml", false, image.Point{}},
	}
	for _, c := range cases {
		t.Run(c.ref, func(t *testing.T) {
			img := LoadImage(c.ref)
			if !img.Ready() || img.Err() != nil {
				t.Fatalf("LoadImage err: %v", img.Err())
			}
			if img.MIME() != c.mime {
				t.Fatalf("MIME = %q, want %q", img.MIME(), c.mime)
			}
			if !strings.HasPrefix(img.Src(), "data:"+c.mime+";base64,") {
				t.Fatalf("Src prefix = %q", img.Src()[:min(len(img.Src()), 40)])
			}
			if got := img.Decoded() != nil; got != c.decoded {
				t.Fatalf("Decoded present = %v, want %v", got, c.decoded)
			}
			if c.decoded {
				if b := img.Decoded().Bounds(); b.Dx() != c.wantDims.X || b.Dy() != c.wantDims.Y {
					t.Fatalf("bounds = %v, want %v", b, c.wantDims)
				}
			}
		})
	}
	// Data 返回副本、Err 为 nil、Ref 保留原引用
	img := LoadImage("res://imgs/logo.png")
	d1 := img.Data()
	d2 := img.Data()
	if !bytes.Equal(d1, png) || !bytes.Equal(d1, d2) {
		t.Fatal("Data should equal source bytes")
	}
	d1[0] ^= 0xff
	if !bytes.Equal(img.Data(), png) {
		t.Fatal("Data should return a copy")
	}
	if img.Err() != nil || img.Ref() != "res://imgs/logo.png" {
		t.Fatalf("Err/Ref wrong: %v / %q", img.Err(), img.Ref())
	}
}

func TestCacheReuse(t *testing.T) {
	Reset()
	ClearCache()
	SetCacheCap(DefaultCacheCap)
	png := pngBytes(t, 2, 2, color.RGBA{0, 255, 0, 255})
	dir := setupImageDir(t, map[string][]byte{"a.png": png})
	MustMount("imgs", dir)
	before := CacheStats()

	first := LoadImage("res://imgs/a.png")
	second := LoadImage("res://imgs/a.png")
	if first != second {
		t.Fatal("same ref should return same cached *Image")
	}
	after := CacheStats()
	if after.Misses-before.Misses != 1 || after.Hits-before.Hits != 1 {
		t.Fatalf("stats = %+v (before %+v)", after, before)
	}
	if after.Entries < 1 || after.Bytes < uint64(len(png)) {
		t.Fatalf("cache stats wrong: %+v", after)
	}
	// 裸绝对路径与 res:// 指向同一文件 → 同一 key → 复用同一实例
	bare := LoadImage(filepath.Join(dir, "a.png"))
	if bare != first {
		t.Fatal("res:// and bare path to same file should share cache entry")
	}
}

func TestNegativeCache(t *testing.T) {
	Reset()
	ClearCache()
	dir := t.TempDir()
	MustMount("imgs", dir)
	a := LoadImage("res://imgs/missing.png")
	b := LoadImage("res://imgs/missing.png")
	if a.Ready() || a.Err() == nil {
		t.Fatal("missing file should not be ready")
	}
	if a != b {
		t.Fatal("failed load should be negatively cached and reused")
	}
	if a.Src() != "" || a.Data() != nil {
		t.Fatal("failed Image should expose empty Src/Data")
	}
}

func TestLRUEviction(t *testing.T) {
	Reset()
	ClearCache()
	SetCacheCap(2)
	defer SetCacheCap(DefaultCacheCap)
	png := pngBytes(t, 1, 1, color.RGBA{0, 0, 255, 255})
	dir := setupImageDir(t, map[string][]byte{
		"a.png": png,
		"b.png": png,
		"c.png": png,
	})
	MustMount("imgs", dir)

	a := LoadImage("res://imgs/a.png")
	LoadImage("res://imgs/b.png")
	before := CacheStats().Evictions
	LoadImage("res://imgs/c.png") // 应淘汰 a
	after := CacheStats()
	if after.Evictions-before < 1 {
		t.Fatal("LRU eviction should increment counter")
	}
	if after.Entries != 2 {
		t.Fatalf("entries = %d, want 2", after.Entries)
	}
	if Reload("res://imgs/a.png") == a {
		t.Fatal("evicted entry should be reloaded as new object")
	}
}

func TestConcurrentSingleflight(t *testing.T) {
	Reset()
	ClearCache()
	SetCacheCap(DefaultCacheCap)
	png := pngBytes(t, 4, 4, color.RGBA{10, 20, 30, 255})
	dir := setupImageDir(t, map[string][]byte{"x.png": png})
	MustMount("imgs", dir)

	missBefore := CacheStats().Misses
	const n = 32
	results := make([]*Image, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = LoadImage("res://imgs/x.png")
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < n; i++ {
		if results[i] != results[0] {
			t.Fatalf("result[%d] != result[0]: singleflight failed", i)
		}
	}
	if delta := CacheStats().Misses - missBefore; delta != 1 {
		t.Fatalf("misses delta = %d, want 1 (singleflight)", delta)
	}
}

func TestEvictClearReload(t *testing.T) {
	Reset()
	ClearCache()
	png := pngBytes(t, 2, 2, color.RGBA{1, 2, 3, 255})
	dir := setupImageDir(t, map[string][]byte{"a.png": png})
	MustMount("imgs", dir)
	ref := "res://imgs/a.png"

	a := LoadImage(ref)
	if !Evict(ref) {
		t.Fatal("Evict should hit")
	}
	b := LoadImage(ref)
	if a == b {
		t.Fatal("after Evict, LoadImage should create new object")
	}
	// 改文件内容后 Reload 应读到新字节
	newPNG := pngBytes(t, 5, 5, color.RGBA{9, 9, 9, 255})
	if err := os.WriteFile(filepath.Join(dir, "a.png"), newPNG, 0644); err != nil {
		t.Fatal(err)
	}
	c := Reload(ref)
	if c == b || !bytes.Equal(c.Data(), newPNG) {
		t.Fatal("Reload should pick up new bytes")
	}
	ClearCache()
	if s := CacheStats(); s.Entries != 0 || s.Bytes != 0 {
		t.Fatalf("ClearCache should empty cache: %+v", s)
	}
}

func TestDataURIRef(t *testing.T) {
	ClearCache()
	png := pngBytes(t, 2, 2, color.RGBA{200, 100, 50, 255})
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	img := LoadImage(uri)
	if !img.Ready() || img.MIME() != "image/png" {
		t.Fatalf("data URI load failed: %v / %s", img.Err(), img.MIME())
	}
	if !bytes.Equal(img.Data(), png) || img.Decoded() == nil {
		t.Fatal("data URI should decode to image.Image")
	}
	// src 形态归一为标准 data URI
	if !strings.HasPrefix(img.Src(), "data:image/png;base64,") {
		t.Fatalf("Src = %q", img.Src()[:min(len(img.Src()), 40)])
	}
}

func TestSVGDataURINoExt(t *testing.T) {
	ClearCache()
	uri := "data:image/svg+xml;utf8," + svgSource
	img := LoadImage(uri)
	if !img.Ready() || img.MIME() != "image/svg+xml" {
		t.Fatalf("svg data URI: %v / %s", img.Err(), img.MIME())
	}
	if img.Decoded() != nil {
		t.Fatal("SVG should have nil Go-side decoded image")
	}
	if !strings.HasPrefix(img.Src(), "data:image/svg+xml;base64,") {
		t.Fatalf("Src = %q", img.Src()[:min(len(img.Src()), 45)])
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(img.Src(), "data:image/svg+xml;base64,"))
	if err != nil || string(decoded) != svgSource {
		t.Fatalf("base64 roundtrip failed: %v", err)
	}
}

func TestUnmountedNamespaceFailed(t *testing.T) {
	Reset()
	ClearCache()
	img := LoadImage("res://nope/a.png")
	if img.Ready() || img.Err() == nil || !strings.Contains(img.Err().Error(), "未挂载") {
		t.Fatalf("unmounted namespace should fail with clear error: %v", img.Err())
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
