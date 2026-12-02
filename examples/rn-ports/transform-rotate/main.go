// 排序箭头翻转桌面入口（RN transform:[{rotate}] 的 GX 移植）。
// 静止箭头标记在左，rotate(180deg) 后标记翻到右侧，验证三端 transform 绘制生效。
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
		return Build_transform_rotate_view(nop)
	}, gxapp.WindowConfig{Title: "Transform Rotate (GX port)", Width: 420, Height: 300})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
