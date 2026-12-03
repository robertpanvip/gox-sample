package d08

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// enum 枚举：类型 + 常量 + String() + Parse<T>()，三种拼写指向同一符号
type Color string
const (
	ColorRed Color = "#ef4444"
	ColorGreen Color = "#22c55e"
	ColorBlue Color = "#3b82f6"
)
func (x Color) String() string { return string(x) }
func ParseColor(s string) (Color, bool) {
	switch s {
	case "#ef4444":
		return ColorRed, true
	case "#22c55e":
		return ColorGreen, true
	case "#3b82f6":
		return ColorBlue, true
	}
	return "", false
}

var idx = Signal.New(0)
func next() { idx((idx() + 1) % 3 )}
 func View() *scene.Instance {
    cs := []Color{ColorRed, ColorGreen, ColorBlue}
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"换色",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:3,},scene.Op{Code:scene.OpDynChild,Slot:4,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:5,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return next }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return scene.Style{Background:string(cs[idx()]),Padding:"20",BorderRadius:"8",Color:"#fff",} }, func() any{ return cs[idx()] })
}
