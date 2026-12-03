package d06

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// JSX 条件分支：if/else 编译成细粒度 Branch，条件变化只换分支子树
var on = Signal.New(true)
func toggle() { on(!on() )}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"切换分支",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpBranch,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:5,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return toggle }, func() any{ return scene.Style{Background:"#3b82f6",Padding:"8",BorderRadius:"6",} }, func() any{ return scene.Style{Padding:"16",BorderRadius:"8",} }, scene.BranchGetter(func() int{if on() { return 0 }
return 1 }, func() *scene.Instance { return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"#frag",},scene.Op{Code:scene.OpElem,Arg:"b",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpChildText,Arg:"ON · 分支 A",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return scene.Style{Color:"#4ec9b0",FontSize:"18",} }) }, func() *scene.Instance { return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"#frag",},scene.Op{Code:scene.OpElem,Arg:"b",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpChildText,Arg:"OFF · 分支 B",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:1,}, func() any{ return scene.Style{Color:"#f87171",FontSize:"18",} }) }))
}
