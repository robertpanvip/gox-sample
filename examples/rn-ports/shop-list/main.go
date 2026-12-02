// 商品列表桌面入口（RN Shop-React-Native 单行分隔线 borderBottomWidth:0.5 的 GX 移植）。
// 每行底部浅灰分隔线验证单边边框渲染。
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
		return Build_shop_list_view(nop)
	}, gxapp.WindowConfig{Title: "Shop List (GX port)", Width: 400, Height: 360})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
