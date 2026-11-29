// 卡片阴影界面 —— 移植自 EleTeam/Shop-React-Native 的 sortTypeCell / shadowLine：
//   shadowColor: 'gray',
//   shadowOffset: {x:1.5, y:1},
//   shadowOpacity: 0.5,
// 这是 RN iOS 阴影的标准拆分写法（该 app 用 5+ 处）。GX 三端原先只认统一
// box-shadow 字符串，拆分写法全部被忽略 → 桌面端卡片没有阴影（三端不一致）。
// GX 静态 prop 只传字符串，offset 扁平化为 shadow-offset-x / shadow-offset-y。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// ShadowCard 带拆分阴影的卡片：对齐 RN sortTypeCell 样式。
 func ShadowCard(props gxscene.Props) *gxscene.Instance {
    label := gxscene.Get[string](props, "label")
    l := label()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"300",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"72",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"10",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"18",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"16",Key:"padding-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"gray",Key:"shadow-color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1.5",Key:"shadow-offset-x",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"shadow-offset-y",},gxscene.Op{Code:gxscene.OpAttr,Arg:"0.5",Key:"shadow-opacity",},gxscene.Op{Code:gxscene.OpAttr,Arg:"3",Key:"shadow-radius",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"18",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#333333",Key:"color",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return l })
}

// Build_card_shadow_view 三张阴影卡片 + 一张对照（统一 box-shadow）。
 func Build_card_shadow_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#eef1f5",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding-top",},gxscene.Op{Code:gxscene.OpComp,Arg:"ShadowCard",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"ShadowCard",Slot:1,},gxscene.Op{Code:gxscene.OpComp,Arg:"ShadowCard",Slot:2,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return ShadowCard(gxscene.Props{"label":"商品卡片 A","handler":func() any{ return handler },}) }, func() any{ return ShadowCard(gxscene.Props{"label":"商品卡片 B","handler":func() any{ return handler },}) }, func() any{ return ShadowCard(gxscene.Props{"label":"商品卡片 C","handler":func() any{ return handler },}) })
}
