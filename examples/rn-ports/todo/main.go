// Todo 桌面入口（RN Todo 完成项删除线的 GX 移植）。
// 完成项 "write tests" 带 text-decoration:line-through，验证三端删除线渲染。
package main

import (
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	rb "github.com/gox-projects/gox-backend/rust/go"
)

func main() {
	s := New_store()
	s.Add_todo("buy milk")
	s.Add_todo("write tests")
	s.Toggle_todo("2") // 完成第 2 项 → 删除线
	_ = s

	handle := gxapp.Use(rb.NewBackend())
	nop := gxscene.Handler(func(ctx gxscene.EventContext) {})
	app, err := handle.Render(func() any {
		return Build_todo_view(nop)
	}, gxapp.WindowConfig{Title: "Todo (GX port)", Width: 400, Height: 300})
	if err != nil {
		panic(err)
	}
	defer handle.Close()
	_ = app
	handle.Run()
}
