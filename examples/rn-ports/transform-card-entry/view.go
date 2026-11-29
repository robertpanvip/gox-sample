// 投资卡片入场动画 —— 移植自 cavos-labs/cavos-mobile 的
// app/Investments.js:312-322 mainCard：
//   transform: [
//     { translateY: slideAnim },  // Animated.Value 30 → 0
//     { scale: scaleAnim },       // Animated.Value 0.95 → 1
//   ]
// 页面加载时主投资卡片从下方 30px、缩放 0.95 滑入放大到最终位置。
// GX 三端此前只解析 transform 的 translate/scale 分量却在绘制端丢弃，
// 卡片不会位移/缩放。本样本用横向渐变 + 圆角 + 白边的卡片让仿射变换可见：
//   - 静止基准：scale(1)  translateY(0)   —— 卡片在预期位置、满尺寸；
//   - 入场起点：scale(.95) translateY(30) —— 卡片下移 30px 且略缩；
//   - 夸张对照：scale(.6)  translateY(14) —— 缩放/平移效果放大便于核验。
// transform 直接落在卡片叶节点自身（与 RN Animated.View 一致）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// EntryCard 投资卡片：单节点 + 不对称横向渐变，transform 作用于自身。
 func EntryCard(props gxscene.Props) *gxscene.Instance {
    tf := gxscene.Get[string](props, "transform")
    t := tf()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"180",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"90",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"linear-gradient(90deg, #16a34a 0%, #7c3aed 100%)",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"2",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"border-color",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"transform",Slot:0,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return t })
}

// Build_transform_card_entry_view 三行对照，验证 translateY/scale 真实绘制生效。
 func Build_transform_card_entry_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#0f172a",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"flex-start",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding-top",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#e2e8f0",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"静止基准（scale=1, translateY=0）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"EntryCard",Slot:0,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#94a3b8",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"56",Key:"margin-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"入场起点（scale=0.95, translateY=30）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"EntryCard",Slot:1,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#94a3b8",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"56",Key:"margin-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"8",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"夸张对照（scale=0.6, translateY=14）",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"EntryCard",Slot:2,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return EntryCard(gxscene.Props{"transform":"translateY(0px) scale(1)","handler":func() any{ return handler },}) }, func() any{ return EntryCard(gxscene.Props{"transform":"translateY(30px) scale(0.95)","handler":func() any{ return handler },}) }, func() any{ return EntryCard(gxscene.Props{"transform":"translateY(14px) scale(0.6)","handler":func() any{ return handler },}) })
}
