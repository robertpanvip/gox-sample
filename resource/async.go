// Image 的异步通知层：发布订阅 + 执行上下文注入。
//
// 分层原则：本包不依赖任何 UI / 响应式系统。加载完成是一个"事件"，
// 如何消费（同步读字节、投递 UI 重绘、投递其它线程）由订阅方通过
// Dispatcher 注入决定 —— resource 只负责"发布事件"。
//
// Dispatcher 的签名与 gx-core 的 signal.Safe 完全一致，UI 场景可直接传入；
// headless / 预加载 / 测试场景传 nil，回调在发布方 goroutine 同步执行。
package resource

import (
	"sync"
	"sync/atomic"
)

// Dispatcher 决定回调的执行上下文。
//
//   - nil：回调在发布方 goroutine 同步直接执行（零依赖，headless 友好）；
//   - signal.Safe：回调被投递到 UI Runtime，内部可安全读写 Signal 驱动重绘。
//
// 签名为 func(func()) error，与 gx-core/runtime/signal.Safe 完全一致。
// 返回非 nil 表示投递失败、fn 未执行；这类失败计入 AsyncStats.Dropped。
type Dispatcher func(fn func()) error

// Listener 是加载完成事件的订阅回调。成功与失败都会经对应入口触发，
// 用 im.Ready() / im.Err() 可区分。
type Listener func(*Image)

// AsyncStatsSnapshot 是回调派发的观测快照。
type AsyncStatsSnapshot struct {
	Delivered uint64 // 成功执行的回调数（含同步直接执行）
	Dropped   uint64 // dispatch 返回错误而丢弃的回调数
}

var (
	asyncDelivered atomic.Uint64
	asyncDropped   atomic.Uint64
)

// AsyncStats 返回回调派发统计快照。
func AsyncStats() AsyncStatsSnapshot {
	return AsyncStatsSnapshot{
		Delivered: asyncDelivered.Load(),
		Dropped:   asyncDropped.Load(),
	}
}

// dispatchCall 按 d 的约定执行 fn 并记账。d 为 nil 时同步直接执行。
func dispatchCall(d Dispatcher, fn func()) error {
	if fn == nil {
		return nil
	}
	if d == nil {
		fn()
		asyncDelivered.Add(1)
		return nil
	}
	if err := d(fn); err != nil {
		asyncDropped.Add(1)
		return err
	}
	asyncDelivered.Add(1)
	return nil
}

// Subscription 是一次后台加载的发布订阅句柄。
// 可注册任意多个 OnLoad / OnError 监听者；加载完成后广播给全部监听者。
// 加载已完成（含失败）后才注册的监听者会立即收到当前结果。
type Subscription struct {
	mu       sync.Mutex
	dispatch Dispatcher
	done     bool
	img      *Image
	loads    []Listener
	errors   []func(error)
}

// LoadImageAsync 后台加载图片并返回订阅句柄，不阻塞调用方。
// 加载走 LoadImage 的缓存 / 单飞 / LRU；本层只管"何时发布"与"在哪个上下文发布"。
// dispatch 见 Dispatcher：nil 时回调在后台加载完成的 goroutine 直接执行。
func LoadImageAsync(ref string, dispatch Dispatcher) *Subscription {
	s := &Subscription{dispatch: dispatch}
	go func() {
		img := LoadImage(ref)
		s.mu.Lock()
		s.img = img
		s.done = true
		loads, errors := s.loads, s.errors
		s.loads, s.errors = nil, nil
		s.mu.Unlock()

		for _, fn := range loads {
			_ = dispatchCall(dispatch, func() { fn(img) })
		}
		if !img.Ready() {
			err := img.Err()
			for _, fn := range errors {
				_ = dispatchCall(dispatch, func() { fn(err) })
			}
		}
	}()
	return s
}

// OnLoad 注册成功监听；已加载完成时按 dispatch 立即派发当前结果。
func (s *Subscription) OnLoad(fn Listener) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	if s.done {
		img := s.img
		s.mu.Unlock()
		if img.Ready() {
			_ = dispatchCall(s.dispatch, func() { fn(img) })
		}
		return
	}
	s.loads = append(s.loads, fn)
	s.mu.Unlock()
}

// OnError 注册失败监听；已加载完成时按 dispatch 立即派发当前错误。
func (s *Subscription) OnError(fn func(error)) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	if s.done {
		img := s.img
		s.mu.Unlock()
		if !img.Ready() {
			err := img.Err()
			_ = dispatchCall(s.dispatch, func() { fn(err) })
		}
		return
	}
	s.errors = append(s.errors, fn)
	s.mu.Unlock()
}

// Ready 报告后台加载是否已结束（成功或失败）。
func (s *Subscription) Ready() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done
}

// Image 返回加载结果；未完成时为 nil。
func (s *Subscription) Image() *Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.img
}

// Subscribe 是 LoadImage 同步结果的便捷发布入口：把已就绪的 im 按 dispatch
// 派发给 fn（nil dispatch 即同步调用）。多订阅者各自独立，互不影响。
func (im *Image) Subscribe(fn Listener, dispatch Dispatcher) error {
	if fn == nil {
		return nil
	}
	return dispatchCall(dispatch, func() { fn(im) })
}
