// 字间距标题桌面入口（RN letterSpacing 的 GX 移植）。
// 三行对照：spacing 0 / 1（RN 真实值）/ 8（夸张），
// 验证三端 letter-spacing 真实作用于文本 measure 与绘制。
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
		return Build_letter_spacing_title_view(nop)
	}, gxapp.WindowConfig{Title: "Letter Spacing Title (GX port)", Width: 460, Height: 300})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
