package d05

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
    Signal "github.com/robertpanvip/gox-core/runtime/signal"
)

// Signal.computed 派生 + Signal.batch 合并 + 事件传函数原值
var price = Signal.New(10)
var qty = Signal.New(2)
var total = Signal.Computed(func() any {return price() * qty()})
func bump() {
    Signal.Batch(func() {
        price(price() + 1)
        qty(qty() + 1)
    })
}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpChildText,Arg:"Total: ",},scene.Op{Code:scene.OpDynChild,Slot:1,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"加价加量",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"6",} }, func() any{ return total() }, func() any{ return bump })
}