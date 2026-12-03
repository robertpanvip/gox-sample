// 食物详情头部桌面入口（RN paddingHorizontal/paddingVertical + 逐边 padding 的 GX 移植）。
// 验证三端对 RN 内边距简写与逐边写法的布局一致性。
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
		return Build_food_info_header_view(nop)
	}, app.WindowConfig{Title: "Food Info Header (GX port)", Width: 420, Height: 300})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
