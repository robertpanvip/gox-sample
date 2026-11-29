// 排序箭头翻转界面 —— 移植自 EleTeam/Shop-React-Native 的
// pages/FoodsList.js:196 与 pages/Search.js:404：
//   transform: [{ rotate: this.state.angleRotation.interpolate({
//       inputRange: [0, 1], outputRange: ['0deg', '180deg'] }) }]
// 用户点击排序方式时，箭头图标旋转 180°（升序 ↔ 降序）。
// GX 三端此前把 transform prop 解析后丢弃（绘制端零消费），箭头不会翻转。
// 本样本用一条"左红右蓝"的渐变条模拟箭头：旋转 180° 后变成"左蓝右红"，
// transform 直接落在该叶节点自身（与 RN Animated.Image 一致）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// SortArrow 排序箭头：单节点 + 不对称横向渐变，transform 作用于自身。
 func SortArrow(props gxscene.Props) *gxscene.Instance {
    angle := gxscene.Get[string](props, "angle")
    a := angle()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"120",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"linear-gradient(90deg, #ef4444 0%, #3b82f6 100%)",Key:"bg",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"transform",Slot:0,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return a })
}

// Build_transform_rotate_view 上下两行：静止箭头 + 翻转 180° 箭头，便于对照。
 func Build_transform_rotate_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f8fafc",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"padding-top",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#334155",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"0",Key:"margin-top",},gxscene.Op{Code:gxscene.OpChildText,Arg:"排序箭头（静止 0deg）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SortArrow",Slot:0,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#334155",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"28",Key:"margin-top",},gxscene.Op{Code:gxscene.OpChildText,Arg:"点击排序后（翻转 180deg）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SortArrow",Slot:1,},gxscene.Op{Code:gxscene.OpClose,},},N:2,}, func() any{ return SortArrow(gxscene.Props{"angle":"rotate(0deg)","handler":func() any{ return handler },}) }, func() any{ return SortArrow(gxscene.Props{"angle":"rotate(180deg)","handler":func() any{ return handler },}) })
}
