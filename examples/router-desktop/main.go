// router-desktop：在真实桌面窗口（Rust/winit 后端）里跑 gxrouter 转场。
// 用手动 FrameScheduler 精确控制转场时序：opacity 起点保持 200ms 再推进到 1，
// 让桌面后端 Animator 有确定的起点帧可插值，从而呈现真实淡入。
package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	rb "github.com/gox-projects/gox-backend/rust/go"
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	gxrouter "github.com/robertpanvip/gox-core/runtime/router"
)

// manualFrames 把 router.play() 的「推进到 1」回调存起来，由应用按时序触发。
// 这样 opacity=0 起点能保持足够久（多帧），Animator 才有确定的插值起点。
type manualFrames struct {
	mu sync.Mutex
	fn func(int64)
}

func (m *manualFrames) AfterFrame(fn func(int64)) {
	m.mu.Lock()
	m.fn = fn
	m.mu.Unlock()
}

func (m *manualFrames) trigger() {
	m.mu.Lock()
	fn := m.fn
	m.fn = nil
	m.mu.Unlock()
	if fn != nil {
		fn(time.Now().UnixMilli())
	}
}

func page(bg, title, sub string) gxrouter.View {
	return func(r *gxrouter.Router) *gxscene.Instance {
		return gxscene.Render(gxscene.Template{
			Ops: []gxscene.Op{
				{Code: gxscene.OpElem, Arg: "div"},
				{Code: gxscene.OpAttr, Key: "width", Arg: "720"},
				{Code: gxscene.OpAttr, Key: "height", Arg: "440"},
				{Code: gxscene.OpAttr, Key: "bg", Arg: bg},
				{Code: gxscene.OpAttr, Key: "flex-direction", Arg: "column"},
				{Code: gxscene.OpAttr, Key: "align-items", Arg: "center"},
				{Code: gxscene.OpAttr, Key: "justify-content", Arg: "center"},
				{Code: gxscene.OpAttr, Key: "padding", Arg: "20"},
				{Code: gxscene.OpElem, Arg: "div"},
				{Code: gxscene.OpAttr, Key: "color", Arg: "#ffffff"},
				{Code: gxscene.OpAttr, Key: "font-size", Arg: "72"},
				{Code: gxscene.OpAttr, Key: "weight", Arg: "bold"},
				{Code: gxscene.OpChildText, Arg: title},
				{Code: gxscene.OpClose},
				{Code: gxscene.OpElem, Arg: "div"},
				{Code: gxscene.OpAttr, Key: "color", Arg: "#e8eefc"},
				{Code: gxscene.OpAttr, Key: "font-size", Arg: "22"},
				{Code: gxscene.OpChildText, Arg: sub},
				{Code: gxscene.OpClose},
				{Code: gxscene.OpClose},
			},
			N: 0,
		})
	}
}

func main() {
	dur := 6000 * time.Millisecond
	r := gxrouter.New(gxrouter.WithTransition(gxrouter.Fade(dur)))
	r.Register("/", page("#3457c8", "首页", "GoX Router · 桌面端淡入转场"))
	r.Register("/list", page("#c8324b", "列表", "从首页切换到列表页"))
	r.Register("/about", page("#12795e", "关于", "Rust 后端真实窗口渲染"))

	frames := &manualFrames{}
	r.SetFrameScheduler(frames)

	handle := gxapp.Use(rb.NewBackend())
	cfg := gxapp.WindowConfig{Title: "GoX-Router-Demo", Width: 720, Height: 440}
	app, err := handle.Render(func() any { return r.View() }, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Render:", err)
		os.Exit(1)
	}
	_ = app

	// 导航循环：起点保持 200ms → 推进到 1 → 等转场结束 + 稳定期。
	go func() {
		paths := []string{"/list", "/about", "/"}
		i := 0
		time.Sleep(2 * time.Second)
		for {
			p := paths[i%len(paths)]
			fmt.Printf("NAV %s at %s\n", p, time.Now().Format("15:04:05.000"))
			r.Navigate(p) // play(): opacity=0，注册 AfterFrame
			time.Sleep(200 * time.Millisecond) // 让 opacity=0 起点渲染若干帧
			frames.trigger()                    // opacity=1，Animator 开始 2.4s 淡入
			fmt.Printf("TRIGGER at %s\n", time.Now().Format("15:04:05.000"))
			i++
			time.Sleep(9 * time.Second)
		}
	}()

	fmt.Println("READY window=720x440 title=GoX-Router-Demo")
	handle.Run()
}
