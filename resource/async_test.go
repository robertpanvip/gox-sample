package resource

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// curGoid 取当前 goroutine id，用于验证 Dispatcher 确实把回调换到了目标上下文。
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

// goDispatcher 造一个单线程"执行上下文"：所有回调都投递到一个专属 goroutine。
// 返回 dispatcher 与该 goroutine 的 id，用于验证回调不在发布方 goroutine 执行。
func goDispatcher() (Dispatcher, <-chan uint64) {
	ch := make(chan func(), 1<<16)
	goidCh := make(chan uint64, 1)
	go func() {
		goidCh <- curGoid()
		for fn := range ch {
			fn()
		}
	}()
	var d Dispatcher = func(fn func()) error {
		ch <- fn
		return nil
	}
	return d, goidCh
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

// TestDispatchNilRunsDirectly 验证 dispatch=nil 时回调同步直接执行（零依赖路径）。
func TestDispatchNilRunsDirectly(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "direct.png")
	img := LoadImage(ref)

	callerGoid := curGoid()
	var gotGoid uint64
	called := false
	err := img.Subscribe(func(*Image) {
		gotGoid = curGoid()
		called = true
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !called || gotGoid != callerGoid {
		t.Fatalf("nil dispatch 应同步在调用 goroutine 执行: called=%v goid=%d caller=%d", called, gotGoid, callerGoid)
	}
}

// TestDispatcherMovesContext 验证自定义 Dispatcher 把回调换到目标 goroutine 执行，
// 且执行上下文与发布方不同——这是"回调上下文由调用方决定"的核心契约。
func TestDispatcherMovesContext(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "ctx.png")
	img := LoadImage(ref)

	d, goidCh := goDispatcher()
	targetGoid := <-goidCh
	callerGoid := curGoid()
	if targetGoid == callerGoid {
		t.Fatal("测试 dispatcher 必须与调用方不同 goroutine")
	}

	done := make(chan struct{})
	var gotGoid uint64
	err := img.Subscribe(func(*Image) {
		gotGoid = curGoid()
		close(done)
	}, d)
	if err != nil {
		t.Fatal(err)
	}
	waitSignal(t, done, "dispatcher 回调")
	if gotGoid != targetGoid {
		t.Fatalf("回调在 goroutine %d 执行，期望 %d", gotGoid, targetGoid)
	}
}

// TestLoadImageAsyncPubSub 验证一次后台加载广播给多个订阅者，各自独立触发。
func TestLoadImageAsyncPubSub(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "multi.png")

	sub := LoadImageAsync(ref, nil)
	const n = 8
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		sub.OnLoad(func(got *Image) {
			defer wg.Done()
			if !got.Ready() {
				t.Error("OnLoad 收到未就绪 Image")
			}
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	waitSignal(t, done, "多订阅者广播")
	if !sub.Ready() || sub.Image() == nil {
		t.Fatal("加载完成后 Ready/Image 应就绪")
	}
}

// TestLateSubscriberGetsCurrentResult 验证加载完成后才注册的监听者立即收到当前结果。
func TestLateSubscriberGetsCurrentResult(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "late.png")

	sub := LoadImageAsync(ref, nil)
	// 等到加载完成
	deadline := time.Now().Add(2 * time.Second)
	for !sub.Ready() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !sub.Ready() {
		t.Fatal("加载未结束")
	}

	called := make(chan struct{})
	sub.OnLoad(func(*Image) { close(called) })
	waitSignal(t, called, "迟注册监听者")
}

// TestOnErrorDispatch 验证失败引用走 OnError 并按 dispatch 派发错误。
func TestOnErrorDispatch(t *testing.T) {
	_ = setupImgs(t)
	sub := LoadImageAsync("res://imgs/missing.png", nil)

	gotErr := make(chan error, 1)
	sub.OnError(func(err error) { gotErr <- err })
	select {
	case err := <-gotErr:
		if err == nil {
			t.Fatal("OnError 收到 nil 错误")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OnError 超时")
	}
	// 失败图不触发 OnLoad
	sub.OnLoad(func(*Image) { t.Error("失败图触发了 OnLoad") })
}

// TestDispatchFailureDropped 验证 dispatch 返回错误时回调不执行且计入 Dropped。
func TestDispatchFailureDropped(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "drop.png")
	img := LoadImage(ref)

	bad := Dispatcher(func(func()) error { return errors.New("rejected") })
	before := AsyncStats()
	called := false
	err := img.Subscribe(func(*Image) { called = true }, bad)
	if err == nil {
		t.Fatal("dispatch 失败应返回错误")
	}
	if called {
		t.Fatal("dispatch 失败但回调仍执行")
	}
	if d := AsyncStats().Dropped - before.Dropped; d != 1 {
		t.Fatalf("Dropped 增量 = %d, want 1", d)
	}
}

// TestConcurrentSingleflightWithDispatcher 验证并发订阅共享单飞加载，
// 且每个订阅者经 dispatcher 收到一次通知。
func TestConcurrentSingleflightWithDispatcher(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "flight.png")
	d, goidCh := goDispatcher()
	targetGoid := <-goidCh

	before := CacheStats().Misses
	const n = 16
	sub := LoadImageAsync(ref, d)
	// 并发注册（dispatcher 内部单线程串行执行）
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			sub.OnLoad(func(got *Image) {
				if curGoid() != targetGoid {
					t.Error("回调未在 dispatcher 上下文执行")
				}
			})
		}()
	}
	wg.Wait()

	// 用屏障确认所有已投递回调执行完毕
	barrier := make(chan struct{})
	d(func() { close(barrier) })
	waitSignal(t, barrier, "dispatcher 回调排空")

	if d := CacheStats().Misses - before; d != 1 {
		t.Fatalf("加载次数 = %d, want 1（单飞）", d)
	}
}

// TestNilCallbacksSafe 验证 nil 监听者安全忽略。
func TestNilCallbacksSafe(t *testing.T) {
	dir := setupImgs(t)
	ref := writeTestPNG(t, dir, "nil.png")
	sub := LoadImageAsync(ref, nil)
	sub.OnLoad(nil)
	sub.OnError(nil)
	if err := LoadImage(ref).Subscribe(nil, nil); err != nil {
		t.Fatal(err)
	}
}
