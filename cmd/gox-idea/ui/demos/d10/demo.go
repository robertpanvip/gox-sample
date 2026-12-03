package d10

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 对象解构：{ x, y } := p 逐字段取值
type point struct { x int; y int }
func coord() point { return point{x: 3, y: 4} }
 func View() *scene.Instance {
    p := coord()
    var x = p.x
var y = p.y

    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpChildText,Arg:"x = ",},scene.Op{Code:scene.OpDynChild,Slot:2,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpChildText,Arg:"y = ",},scene.Op{Code:scene.OpDynChild,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:5,},scene.Op{Code:scene.OpChildText,Arg:"sum = ",},scene.Op{Code:scene.OpDynChild,Slot:6,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:7,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"6",} }, func() any{ return scene.Style{Color:"#9cdcfe",} }, func() any{ return x }, func() any{ return scene.Style{Color:"#c3e88d",} }, func() any{ return y }, func() any{ return scene.Style{Color:"#858585",} }, func() any{ return x + y })
}
