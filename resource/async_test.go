package resource

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robertpanvip/gox-core/runtime/signal"
)

// curGoid 取当前 goroutine id，用于锁定"回调在 UI Runtime 执行"这一契约。
func curGoid() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	fields := strings.Fields(string(buf[:n]))
	if len(fields) < 2 {
		return 0
	}
	id, _ := strconv.ParseUint(fields[1], 10, 64)
	return id
}

// asyncUIRuntime 是测试用单线程 UI Runtime：所有 signal.Safe 投递都落在唯一
// goroutine 上，模拟真实后端 UIExecutor 的线程亲和性。
type asyncUIRuntime struct {
	ch     chan func()
	done   chan struct{}
	closed atomic.Bool
	goid   uint64
}

func newAsyncUIRuntime(t *testing.T) *asyncUIRuntime {
	t.Helper()
	rt := &asyncUIRuntime{ch: make(chan func(), 1<<16), done: make(chan struct{})}
	old := signal.SetUIPost(func(fn func()) bool {
		if rt.closed.Load() {
			return false
		}
		select {
		case rt.ch <- fn:
			return true
		default:
			return false
		}
	})
	go func() {
		defer close(rt.done)
		rt.goid = curGoid()
		for fn := range rt.ch {
			fn()
		}
	}()
	ready := make(chan struct{})
	select {
	case rt.ch <- func() { close(ready) }:
	case <-time.After(2 * time.Second):
		t.Fatal("UI Runtime 启动超时")
	}
	<-ready // 建立 goid 写入的 happens-before
	t.Cleanup(func() {
		rt.closed.Store(true)
		close(rt.ch)
		<-rt.done
		signal.SetUIPost(old)
	})
	return rt
}

// writeTestPNG 写一张真实 PNG 到临时目录，返回 res:// 引用。
func writeTestPNG(t *testing.T, dir, name string) string {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	im.Set(0, 0, color.RGBA{255, 0, 0, 255})
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return "res://imgs/" + name
}

func setupImgs(t *testing.T) string {
	t.Helper()
	Reset()
	ClearCache()
	dir := t.TempDir()
	MustMount("imgs", dir)
	return dir
}

func waitSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s 超时", what)
	}
}

// TestLoadImageAsyncOnloadInUIRuntime 锁定核心契约：onload 在 UI Runtime 的
// goroutine 上执行，而非后台加载的 goroutine——否则回调里写 Signal 会违规。
func TestLoadImageAsyncOnloadInUIRuntime(t *testing.T) {
	rt := newAsyncUIRuntime(t)
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "logo.png")

	var gotGoid uint64
	var gotReady bool
	loaded := make(chan struct{})
	LoadImageAsync(ref, func(img *Image) {
		gotGoid = curGoid()
		gotReady = img.Ready()
		close(loaded)
	}, func(err error) { t.Errorf("意外 onerror: %v", err) })
	waitSignal(t, loaded, "onload")

	if gotGoid != rt.goid {
		t.Fatalf("onload 在 goroutine %d 执行，期望 UI Runtime %d", gotGoid, rt.goid)
	}
	if !gotReady {
		t.Fatal("onload 收到未就绪的 Image")
	}
}

// TestLoadImageAsyncOnerror 验证失败引用走 onerror 并携带错误。
func TestLoadImageAsyncOnerror(t *testing.T) {
	_ = newAsyncUIRuntime(t)
	setupImgs(t) // imgs 已挂载，但不写文件

	gotErr := make(chan error, 1)
	LoadImageAsync("res://imgs/missing.png", func(*Image) {
		t.Error("失败引用不应触发 onload")
	}, func(err error) { gotErr <- err })
	select {
	case err := <-gotErr:
		if err == nil {
			t.Fatal("onerror 收到 nil 错误")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("onerror 超时")
	}
}

// TestLoadImageAsyncCachedStillAsync 验证命中缓存时回调也不在调用栈内同步执行。
func TestLoadImageAsyncCachedStillAsync(t *testing.T) {
	_ = newAsyncUIRuntime(t)
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "cached.png")
	LoadImage(ref) // 预热缓存

	fired := make(chan struct{})
	LoadImageAsync(ref, func(*Image) { close(fired) }, nil)
	select {
	case <-fired:
		t.Fatal("回调在 LoadImageAsync 调用栈内同步执行了")
	default:
	}
	waitSignal(t, fired, "缓存命中后的异步回调")
}

// TestLoadImageAsyncNilCallbacks 验证两个回调都为 nil 时安全返回。
func TestLoadImageAsyncNilCallbacks(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "nilcb.png")
	LoadImageAsync(ref, nil, nil)
	// 不崩溃即可；后台 goroutine 自然结束。
	img := LoadImage(ref)
	if !img.Ready() {
		t.Fatal("图片应就绪")
	}
}

// TestLoadImageAsyncConcurrentCallbacks 验证并发单飞下每次调用各自触发回调，
// 底层只加载一次（misses 差值为 1），但回调数等于调用数。
func TestLoadImageAsyncConcurrentCallbacks(t *testing.T) {
	_ = newAsyncUIRuntime(t)
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "concurrent.png")

	const n = 16
	before := CacheStats().Misses
	var fired atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		LoadImageAsync(ref, func(*Image) {
			fired.Add(1)
			wg.Done()
		}, func(error) { t.Error("意外 onerror") })
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	waitSignal(t, done, "并发回调")

	if got := fired.Load(); got != n {
		t.Fatalf("回调数 = %d, want %d", got, n)
	}
	if d := CacheStats().Misses - before; d != 1 {
		t.Fatalf("加载次数 = %d, want 1（单飞）", d)
	}
}

// TestOnLoadOnErrorMethods 验证 Image 上的 Web 风格便捷方法。
func TestOnLoadOnErrorMethods(t *testing.T) {
	rt := newAsyncUIRuntime(t)
	dir := setupImgs(t)
	good := writeTestPNG(t, dir, "good.png")

	loaded := make(chan struct{})
	img := LoadImage(good)
	if err := img.OnLoad(func(got *Image) {
		if curGoid() != rt.goid {
			t.Error("OnLoad 回调不在 UI Runtime 执行")
		}
		if got != img {
			t.Error("OnLoad 回调收到的不是同一 Image 实例")
		}
		close(loaded)
	}); err != nil {
		t.Fatal(err)
	}
	waitSignal(t, loaded, "OnLoad 回调")

	bad := LoadImage("res://imgs/absent.png")
	failed := make(chan struct{})
	if err := bad.OnError(func(error) { close(failed) }); err != nil {
		t.Fatal(err)
	}
	waitSignal(t, failed, "OnError 回调")

	// 成功图不触发 OnError，失败图不触发 OnLoad。
	if err := img.OnError(func(error) { t.Error("成功图触发了 OnError") }); err != nil {
		t.Fatal(err)
	}
	if err := bad.OnLoad(func(*Image) { t.Error("失败图触发了 OnLoad") }); err != nil {
		t.Fatal(err)
	}
}

// TestAsyncDropsWhenUINotInitialized 验证 UI Runtime 未注入时回调不执行，
// 且丢弃计入统计（不静默同步兜底，符合 signal 的 P0 契约）。
func TestAsyncDropsWhenUINotInitialized(t *testing.T) {
	old := signal.SetUIPost(nil)
	defer signal.SetUIPost(old)

	posted := make(chan struct{}, 1)
	old2 := signal.SetUIPost(func(func()) bool {
		select {
		case posted <- struct{}{}:
		default:
		}
		return false // 模拟投递被拒
	})
	defer signal.SetUIPost(old2)

	before := AsyncStats()
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "drop.png")
	called := atomic.Bool{}
	LoadImageAsync(ref, func(*Image) { called.Store(true) }, nil)
	waitSignal(t, posted, "回调投递")

	after := AsyncStats()
	if d := after.Dropped - before.Dropped; d != 1 {
		t.Fatalf("Dropped 增量 = %d, want 1", d)
	}
	if called.Load() {
		t.Fatal("投递失败但回调仍被执行了")
	}
}
