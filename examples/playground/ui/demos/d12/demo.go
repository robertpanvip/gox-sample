package d12

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 组件：pub func 返回场景树，props 的 sig 字段保鲜（读到的是实时值）
type cardProps struct {
    title Signal.Signal[string]
}
 func Card(p cardProps) *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"b",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return scene.Style{Background:"#1e293b",Padding:"12",BorderRadius:"8",} }, func() any{ return scene.Style{Color:"#7dd3fc",} }, func() any{ return p.title() })
}
var text = Signal.New("Hello")
func change() { text("Changed" )}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"改标题",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpComp,Arg:"Card",Slot:3,},scene.Op{Code:scene.OpClose,},},N:4,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return change }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return Card(cardProps{title:text,}) })
}
