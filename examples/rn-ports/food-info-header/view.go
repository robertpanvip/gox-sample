// 食物详情页头部 —— 移植自 EleTeam/Shop-React-Native 的 FoodInfo.js / FoodAllIngredient.js：
//   headerSection: { backgroundColor:'white', paddingHorizontal:15, flex:1 }
//   nutritionHeader:{ flexDirection:'row', paddingVertical:15, alignItems:'center' }
//   nutritionItem:  { paddingHorizontal:15 } （逐边拆解等价写法 padding-left/right）
// paddingHorizontal/paddingVertical 是 RN 标准简写（该 app 用 8 处）。GX 三端
// 原先既不认 RN 简写，也不认逐边 padding-left/right/top/bottom（只有 padding 简写），
// 导致这些内边距全部静默失效 → 桌面端/WEB 端文字贴边（三端不一致）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// HeaderSection 对齐 RN headerSection：paddingHorizontal:15 + flex:1。
 func HeaderSection(props gxscene.Props) *gxscene.Instance {
    title := gxscene.Get[string](props, "title")
    t := title()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"340",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-horizontal",},gxscene.Op{Code:gxscene.OpAttr,Arg:"0.5",Key:"border-bottom-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#cccccc",Key:"border-bottom-color",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"22",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#333333",Key:"color",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return t })
}

// NutritionHeader 对齐 RN nutritionHeader：paddingVertical:15 + alignItems:center。
 func NutritionHeader(props gxscene.Props) *gxscene.Instance {
    label := gxscene.Get[string](props, "label")
    l := label()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"340",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-vertical",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-right",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f8f9fa",Key:"bg",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#666666",Key:"color",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return l })
}

// Build_food_info_header_view 食物详情头部 + 营养表头，验证 RN 简写与逐边 padding。
 func Build_food_info_header_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#eef1f5",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"padding-top",},gxscene.Op{Code:gxscene.OpComp,Arg:"HeaderSection",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"NutritionHeader",Slot:1,},gxscene.Op{Code:gxscene.OpClose,},},N:2,}, func() any{ return HeaderSection(gxscene.Props{"title":"鸡胸肉","handler":func() any{ return handler },}) }, func() any{ return NutritionHeader(gxscene.Props{"label":"营养成分 / 每100克","handler":func() any{ return handler },}) })
}
