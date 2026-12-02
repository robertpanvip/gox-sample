// 卡片非等比缩放桌面入口（RN scaleX/scaleY 的 GX 移植）。
// 四行对照：静止基准、横向拉伸(scaleX=1.6)、纵向压扁(scaleY=0.4)、
// 双向+镜像(scaleX=-1.2,scaleY=0.7)，验证三端 transform 的
// scaleX/scaleY 真实作用于绘制几何。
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
		return Build_transform_scale_xy_view(nop)
	}, gxapp.WindowConfig{Title: "Transform ScaleXY (GX port)", Width: 360, Height: 720})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
