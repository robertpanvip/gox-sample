package d03

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// For + item getter（t() 读值）+ 样式进 style struct
var todos = Signal.New([]string{"a", "b", "c"})
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpFor,Slot:1,},scene.Op{Code:scene.OpClose,},},N:2,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"6",} }, scene.ForGetterOfSignal[string](func() []string { return todos() },nil,func(t func() string) *scene.Instance { return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynChild,Slot:0,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return t() }) }))
}