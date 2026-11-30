// 卡片非等比缩放 —— 移植自 RN transform:[{scaleX:x},{scaleY:y}] 的常见写法
// （卡片压扁/拉伸动画、水平镜像 scaleX:-1，常见于 Shop-React-Native /
// cavos-mobile 的活动卡片与图表条）。
// GX 三端此前只解析等比 scale()，scaleX/scaleY 被完全忽略（sx=sy=1），
// Web 靠 CSS 透传天然支持，Skia/Rust 绘制端则丢弃非等比缩放。
// 本样本用横向渐变 + 白边卡片让非等比缩放可见：
//   - 静止基准：无 transform       —— 卡片 180x90 满尺寸；
//   - 横向拉伸：scaleX(1.6)         —— 宽 180→288，高不变；
//   - 纵向压扁：scaleY(0.4)         —— 高 90→36，宽不变；
//   - 双向+镜像：scaleX(-1.2) scaleY(0.7) —— 水平翻转并压扁。
// transform 直接落在卡片叶节点自身（与 RN Animated.View 一致）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// SquashCard 卡片：单节点 + 不对称横向渐变，非等比 transform 作用于自身。
 func SquashCard(props gxscene.Props) *gxscene.Instance {
    tf := gxscene.Get[string](props, "transform")
    t := tf()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"180",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"90",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"linear-gradient(90deg, #f43f5e 0%, #7c3aed 100%)",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"2",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"border-color",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"transform",Slot:0,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return t })
}

// Build_transform_scale_xy_view 四行对照，验证 scaleX/scaleY 真实绘制生效。
 func Build_transform_scale_xy_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#0f172a",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"flex-start",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding-top",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#e2e8f0",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"静止基准（无 transform）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SquashCard",Slot:0,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#94a3b8",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"56",Key:"margin-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"横向拉伸（scaleX=1.6）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SquashCard",Slot:1,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#94a3b8",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"56",Key:"margin-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"纵向压扁（scaleY=0.4）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SquashCard",Slot:2,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#94a3b8",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"56",Key:"margin-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"双向+镜像（scaleX=-1.2, scaleY=0.7）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"SquashCard",Slot:3,},gxscene.Op{Code:gxscene.OpClose,},},N:4,}, func() any{ return SquashCard(gxscene.Props{"transform":"scaleX(1) scaleY(1)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(gxscene.Props{"transform":"scaleX(1.6)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(gxscene.Props{"transform":"scaleY(0.4)","handler":func() any{ return handler },}) }, func() any{ return SquashCard(gxscene.Props{"transform":"scaleX(-1.2) scaleY(0.7)","handler":func() any{ return handler },}) })
}
