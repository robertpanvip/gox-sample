package d07

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// sig 切片增删 + For 响应式列表 + item getter（t() 读值）
var items = Signal.New([]string{"alpha", "beta"})
func add() { items(append(items(), "item") )}
func clear() { items([]string{} )}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:2,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpChildText,Arg:"添加",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:4,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:5,},scene.Op{Code:scene.OpChildText,Arg:"清空",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpFor,Slot:6,},scene.Op{Code:scene.OpClose,},},N:7,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return scene.Style{FlexDirection:"row",Gap:"8",} }, func() any{ return add }, func() any{ return scene.Style{Padding:"8",BorderRadius:"6",} }, func() any{ return clear }, func() any{ return scene.Style{Padding:"8",BorderRadius:"6",} }, scene.ForGetterOfSignal[string](func() []string { return items() },nil,func(t func() string) *scene.Instance { return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpDynChild,Slot:1,},scene.Op{Code:scene.OpClose,},},N:2,}, func() any{ return scene.Style{Color:"#9cdcfe",Padding:"4",} }, func() any{ return t() }) }))
}
