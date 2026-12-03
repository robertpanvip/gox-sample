package d13

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 事件传函数原值：具名函数 / 箭头 / func 字面量 / 带 EventContext 签名
var last = Signal.New("none")
func named() { last("named" )}
func onCtx(e scene.EventContext) { if e.Synthetic != nil { last(string(e.Synthetic.Type) )} }
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"具名函数",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:3,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:4,},scene.Op{Code:scene.OpChildText,Arg:"箭头",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:5,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:6,},scene.Op{Code:scene.OpChildText,Arg:"func 字面量",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:7,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:8,},scene.Op{Code:scene.OpChildText,Arg:"带 ctx",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:9,},scene.Op{Code:scene.OpChildText,Arg:"last: ",},scene.Op{Code:scene.OpDynChild,Slot:10,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:11,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"6",} }, func() any{ return named }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return func() { last("arrow" )} }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return func() { last("literal" )} }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return onCtx }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return scene.Style{Color:"#c3e88d",} }, func() any{ return last() })
}
