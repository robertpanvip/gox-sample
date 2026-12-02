// 井字棋桌面入口（tncasimiro/TicTacToe-ReactNative 的 GX 移植）。
// 证明 RN 的百分比尺寸 + flex-wrap 棋盘写法能在 GX 桌面编译运行。
// 完整交互状态机在 game.go（对齐 RN 逻辑，7 组对比用例覆盖）；
// 场景树结构在 view.go（对齐 RN StyleSheet，界面结构对比覆盖）。
package main

import (
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	rb "github.com/gox-projects/gox-backend/rust/go"
)

func main() {
	g := New_game()
	_ = g

	handle := gxapp.Use(rb.NewBackend())
	nop := gxscene.Handler(func(ctx gxscene.EventContext) {})
	app, err := handle.Render(func() any {
		return Build_tictactoe_view(nop)
	}, gxapp.WindowConfig{Title: "TicTacToe (GX port)", Width: 400, Height: 560})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
