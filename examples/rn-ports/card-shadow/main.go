// 卡片阴影桌面入口（RN 拆分阴影 shadowColor/Offset/Opacity/Radius 的 GX 移植）。
// 三张卡片在浅灰背景上带灰色柔和阴影，验证拆分阴影合成渲染。
package main

import (
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	rb "github.com/gox-projects/gox-backend/rust/go"
)

func main() {
	handle := app.Use(rb.NewBackend())
	nop := scene.Handler(func(ctx scene.EventContext) {})
	app, err := handle.Render(func() any {
		return Build_card_shadow_view(nop)
	}, app.WindowConfig{Title: "Card Shadow (GX port)", Width: 420, Height: 400})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
