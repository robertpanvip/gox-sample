package d09

import Signal "github.com/robertpanvip/gox-core/runtime/signal"
import "fmt"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 模板字符串（反引号内插值）+ 参数默认值（尾部缺失参数自动补全）
func greet(name string , mark string ) string {
    return "你好, "+fmt.Sprint(name)+fmt.Sprint(mark)
}
var who = Signal.New("world")
func fullText() string { return greet(who(),"!") }
func defaultText() string { return greet("GX","!") }
func change() { who("GX" )}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"换名字",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpDynChild,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:5,},scene.Op{Code:scene.OpDynChild,Slot:6,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:7,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return change }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return scene.Style{Color:"#c3e88d",FontSize:"16",} }, func() any{ return fullText() }, func() any{ return scene.Style{Color:"#858585",} }, func() any{ return defaultText() })
}
