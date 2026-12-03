package d14

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// struct sig 字段：显式标注才响应，构造后读到的是实时值
type state struct {
    count Signal.Signal[int]
}
var source = Signal.New(0)
func bump() { source(source() + 1 )}
 func View() *scene.Instance {
    s := state{count: source}
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"+1",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpChildText,Arg:"count: ",},scene.Op{Code:scene.OpDynChild,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:5,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return bump }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return scene.Style{Color:"#9cdcfe",} }, func() any{ return s.count() })
}
