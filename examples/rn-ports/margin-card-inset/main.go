// 卡片横向内缩桌面入口（RN marginHorizontal/marginVertical 的 GX 移植）。
// 三组对照：无 margin / margin-horizontal=20 / 横纵组合，
// 验证三端 margin 横/纵简写真实参与布局（卡片左右内缩 + 上下间距）。
package main

import (
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	rb "github.com/gox-projects/gox-backend/rust/go"
)

func main() {
	handle := gxapp.Use(rb.NewBackend())
	nop := gxscene.Handler(func(ctx gxscene.EventContext) {})
	app, err := handle.Render(func() any {
		return Build_margin_card_inset_view(nop)
	}, gxapp.WindowConfig{Title: "Margin Card Inset (GX port)", Width: 380, Height: 420})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
