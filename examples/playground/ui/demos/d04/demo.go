package d04

import (
    scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// style={{...}} 强类型 struct + 驼峰 key + 伪状态单词 key
 func View() *scene.Instance {
    return scene.Render(scene.Template{Ops:[]scene.Op{scene.Op{Code:scene.OpElem,Arg:"div",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:0,},scene.Op{Code:scene.OpElem,Arg:"b",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:1,},scene.Op{Code:scene.OpChildText,Arg:"Card",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpElem,Arg:"span",},scene.Op{Code:scene.OpDynAttr,Key:"style",Slot:2,},scene.Op{Code:scene.OpChildText,Arg:"用 GX style struct 写的样式",},scene.Op{Code:scene.OpClose,},scene.Op{Code:scene.OpClose,},},N:3,}, func() any{ return scene.Style{Background:"#0b1020",Padding:"20",BorderRadius:"12",FlexDirection:"column",Gap:"8",Hover:&scene.Style{Background:"#1e293b",},} }, func() any{ return scene.Style{Color:"#7dd3fc",FontSize:"24",} }, func() any{ return scene.Style{Color:"#94a3b8",} })
}