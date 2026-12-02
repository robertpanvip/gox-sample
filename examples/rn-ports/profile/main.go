// Profile 桌面入口（RN 圆形头像 border-radius:50% 的 GX 移植）。
// 头像为正方形盒子 + 百分比圆角，验证桌面端画出正圆而非方块。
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
		return Build_profile_view(nop)
	}, gxapp.WindowConfig{Title: "Profile (GX port)", Width: 500, Height: 400})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
