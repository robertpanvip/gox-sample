// Popover 浮层验证 demo（V2 rustbackend）：默认打开一个下拉菜单，首帧截图即可
// 验证浮层定位、层级与遮罩命中，与 backend/rust/go/cmd/overlaydemo 场景一致。
//
// V2 接入层装配：gx.use(Backend) → Use(接口值) + Handle.Render / Handle.Run
// （Host 唯一主循环）。GX_AUTOCLOSE_MS=N 支持脚本化截图验收。
package main

import (
	"fmt"
	"os"
	"time"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	Signal "github.com/robertpanvip/gox-core/runtime/signal"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

func textNode(value, color, size string) *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{
		{Code: scene.OpElem, Arg: "span"},
		{Code: scene.OpAttr, Key: "color", Arg: color},
		{Code: scene.OpAttr, Key: "font-size", Arg: size},
		{Code: scene.OpChildText, Arg: value},
		{Code: scene.OpClose},
	}})
}

func menuItem(label string) *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{
		{Code: scene.OpElem, Arg: "div"},
		{Code: scene.OpAttr, Key: "padding", Arg: "8"},
		{Code: scene.OpAttr, Key: "font-size", Arg: "15"},
		{Code: scene.OpAttr, Key: "color", Arg: widgets.ThemeText},
		{Code: scene.OpChildText, Arg: label},
		{Code: scene.OpClose},
	}})
}

func main() {
	state := widgets.NewPopoverState(true)
	handle := app.Use(rb.NewBackend())
	app, err := handle.Render(func() any {
		return widgets.Col(widgets.FlexProps{Width:Signal.New("640"),Height:"480",Padding:"24",Gap:Signal.New("16"),Bg:widgets.ThemeBg,Align:Signal.New("center"),Children:func() any {
				return []any{
					textNode("Popover / Select 浮层验证 (Rust)", widgets.ThemeAccent, "20"),
					widgets.Popover(widgets.PopoverProps{State:state,Placement:Signal.New("bottom-start"),Offset:Signal.New("8"),Width:Signal.New("180"),Trigger:func() any {
							return widgets.Button(widgets.ButtonProps{Label: Signal.New("选择项 ▾"), Variant: Signal.New("primary"), Width: Signal.New(""), Height: Signal.New(""), Icon: Signal.New(""), OnClick: nil})
						},Content:func() any {
							return widgets.Col(widgets.FlexProps{Gap:Signal.New("2"),Children:func() any {
									return []any{
										menuItem("选项一 · Alpha"),
										menuItem("选项二 · Beta"),
										menuItem("选项三 · Gamma"),
									}
								},Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),Width:Signal.New(""),})
						},Open:Signal.New(false),NoScrim:Signal.New(false),}),
					textNode("上方内容层，用于验证浮层盖在其之上", widgets.ThemeMuted, "13"),
				}
			},AlignItems:Signal.New(""),Justify:Signal.New(""),})
	}, app.WindowConfig{Title: "Overlay Demo (Rust)", Width: 640, Height: 480})
	if err != nil {
		panic(err)
	}
	defer handle.Close() // Handle.Close 级联：窗口 Close + 后端 Shutdown

	win := handle.WindowOf(app).(*rb.Window)
	win.BindApp(app) // GRX3 增量流：Render 后建基线，signal 更新走 delta

	// GX_AUTOCLOSE_MS：到时自动请求关窗（脚本化截图验收）。
	if v := os.Getenv("GX_AUTOCLOSE_MS"); v != "" {
		var ms int
		if cnt, perr := fmt.Sscanf(v, "%d", &ms); perr == nil && cnt > 0 && ms > 0 {
			time.AfterFunc(time.Duration(ms)*time.Millisecond, win.RequestClose)
		}
	}

	handle.Run() // Host 唯一主循环（P4 目标态）
}
