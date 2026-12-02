// 投资卡片入场动画桌面入口（RN translateY + scale 的 GX 移植）。
// 三行对照：静止基准、入场起点(0.95/30px)、夸张对照(0.6/14px)，
// 验证三端 transform 的 translate/scale 真实作用于绘制几何。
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
		return Build_transform_card_entry_view(nop)
	}, gxapp.WindowConfig{Title: "Transform Card Entry (GX port)", Width: 360, Height: 620})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
