// Image 的异步加载层：Web 语义的 onload / onerror 回调。
//
// 设计边界：
//   - 加载仍走同步的 LoadImage（缓存 / 单飞 / LRU 全部复用），只是放进后台
//     goroutine，不阻塞调用方；缓存层本身一行不改。
//   - 回调一律经 signal.Safe 投递回 UI Runtime 执行——signal 有线程守卫，
//     后台 goroutine 直接触碰 Signal 会触发 ThreadViolation；投递后回调里可
//     安全读写 Signal 驱动重绘。
//   - UI Runtime 未初始化 / 已关闭时回调不会执行（不静默退化为同步执行），
//     投递结果可通过 AsyncStats 观测。
//   - 即使命中缓存，回调也只在后台加载完成后异步投递，不在调用栈内同步执行。
package resource

import (
	"sync/atomic"

	"github.com/robertpanvip/gox-core/runtime/signal"
)

// AsyncStatsSnapshot 是异步回调投递的观测快照。
type AsyncStatsSnapshot struct {
	Delivered uint64 // 成功投递到 UI Runtime 的回调数
	Dropped   uint64 // 投递失败（UI 未初始化/已关闭/被拒绝）而丢弃的回调数
}

var (
	asyncDelivered atomic.Uint64
	asyncDropped   atomic.Uint64
)

// AsyncStats 返回异步回调投递统计快照。
func AsyncStats() AsyncStatsSnapshot {
	return AsyncStatsSnapshot{
		Delivered: asyncDelivered.Load(),
		Dropped:   asyncDropped.Load(),
	}
}

// LoadImageAsync 在后台加载图片，完成后把 onload / onerror 投递到 UI 上下文执行。
// 成功调用 onload(img)，失败调用 onerror(err)；任一可为 nil（跳过该回调）。
// 同一引用并发调用共享 LoadImage 的单飞加载，但每次调用各自触发自己的回调。
func LoadImageAsync(ref string, onload func(*Image), onerror func(error)) {
	go func() {
		img := LoadImage(ref)
		if img.Ready() {
			if onload != nil {
				_ = postAsync(func() { onload(img) })
			}
			return
		}
		if onerror != nil {
			err := img.Err()
			_ = postAsync(func() { onerror(err) })
		}
	}()
}

// postAsync 把回调投递到 UI Runtime；投递失败不静默，计入统计并返回错误。
func postAsync(fn func()) error {
	err := signal.Safe(fn)
	if err != nil {
		asyncDropped.Add(1)
	} else {
		asyncDelivered.Add(1)
	}
	return err
}

// OnLoad 在图片加载成功时把 cb 投递到 UI 上下文（对齐 Web 的 img.onload）。
// 失败图片不触发，cb 为 nil 返回 nil；返回值是 signal.Safe 的投递结果。
func (im *Image) OnLoad(cb func(*Image)) error {
	if cb == nil || !im.Ready() {
		return nil
	}
	return postAsync(func() { cb(im) })
}

// OnError 在图片加载失败时把 cb 投递到 UI 上下文（对齐 Web 的 img.onerror）。
// 成功图片不触发，cb 为 nil 返回 nil；返回值是 signal.Safe 的投递结果。
func (im *Image) OnError(cb func(error)) error {
	if cb == nil || im.Ready() {
		return nil
	}
	err := im.Err()
	return postAsync(func() { cb(err) })
}
