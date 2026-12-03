package d11

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
    "fmt"
)

// 联合类型 int | string + is 守卫（擦除为 any 的语法便利层）
type value = any
func show(v any) string {
switch v.(type) {
    case int, string:
    default:
        panic("gx: show: v expects int|string, got a non-matching type")
 }

    if __gx_v_11_5, __gx_ok_11_5 := v.(string); __gx_ok_11_5 { v := __gx_v_11_5; return fmt.Sprint("str:", v) }
    return fmt.Sprint("int:", v)
}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpDynChild,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:5,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"6",} }, func() any{ return scene.Style{Color:"#9cdcfe",} }, func() any{ return show(7) }, func() any{ return scene.Style{Color:"#c3e88d",} }, func() any{ return show("gx") })
}
