package d15

import "github.com/robertpanvip/gox-core/runtime/list"
import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 集合链式：[]T 提升为 List[T]，filter/map/reduce 可换型
var nums = Signal.New(list.List[int]{1, 2, 3, 4, 5})
func shuffle() { nums(list.List[int]{2, 4, 6, 8} )}
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"button",},scene.Op{Code:scene.OpEvent,Key:"onClick",Slot:1,},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"换数据",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpChildText,Arg:"偶数个数: ",},scene.Op{Code:scene.OpDynChild,Slot:3,},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:4,}, func() any{ return scene.Style{FlexDirection:"column",Gap:"8",} }, func() any{ return shuffle }, func() any{ return scene.Style{Padding:"8",} }, func() any{ return len(nums().Filter(func(n int) bool { return n % 2 == 0 })) })
}
