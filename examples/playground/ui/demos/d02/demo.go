package d02

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 事件传函数原值 + sig 读写 + 样式进 style struct
var count = Signal.New(0)
func inc() {
    count(count() + 1)
}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:0,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpChildText,Arg:"Count: ",},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return inc }, func() any{ return scene.Style{Background:"#3b82f6",Padding:"10",} }, func() any{ return count() })
}