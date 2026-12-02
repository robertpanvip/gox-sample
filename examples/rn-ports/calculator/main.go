// Calculator 桌面入口（RNW Calculator 的 GX 移植，证明端到端可编译为桌面 app）。
// 完整交互状态机在 calc.go（对齐 RN 逻辑，15 组对比用例覆盖）；场景树结构在
// view.go（对齐 RN StyleSheet，界面结构对比覆盖）。本入口把二者装配成真实窗口。
package main

import (
    gxscene "github.com/robertpanvip/gox-core/runtime/scene"
    gxapp "github.com/robertpanvip/gox-core/runtime/app"
    rb "github.com/gox-projects/gox-backend/rust/go"
)

func main() {
    // 每次按键：读当前显示 → 状态机 → 生成新场景树（RN setState → React 重渲染
    // 的等价物）。静态演示显示 "0"；交互逻辑由 calc_test.go 的按键序列验证。
    calc := New_calc()
    _ = calc

    handle := gxapp.Use(rb.NewBackend())
    nop := gxscene.Handler(func(ctx gxscene.EventContext) {})
    app, err := handle.Render(func() any {
        return Build_calc_view("0", nop)
    }, gxapp.WindowConfig{Title: "Calculator (GX port)", Width: 400, Height: 640})
    if err != nil { panic(err) }
    defer handle.Close()
    _ = app
    handle.Run()
}
