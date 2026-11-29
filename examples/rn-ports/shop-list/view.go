// 商品列表界面 —— 移植自 EleTeam/Shop-React-Native 的 FoodsList.js（真实开源电商 app，9430 行 / 20+ 页面）。
// 核心样式（对齐 RN StyleSheet.foodsCell）：
//   foodsCell: { flexDirection:'row', padding, borderBottomColor:'#ccc', borderBottomWidth:0.5 }
// 每行底部 0.5px 浅灰分隔线是列表类 app 的高频写法。GX 三端原先只认统一 border，
// 忽略 borderBottomWidth/Color → 桌面端列表行之间无分隔线（三端不一致）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// FoodRow 单个商品行：对齐 RN renderRow 的 foodsCell（图 + 标题/热量 + 底部分隔线）。
 func FoodRow(props gxscene.Props) *gxscene.Instance {
    name := gxscene.Get[string](props, "name")
    calory := gxscene.Get[string](props, "calory")
    n := name()
    c := calory()

    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"340",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"64",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"padding-right",},gxscene.Op{Code:gxscene.OpAttr,Arg:"10",Key:"padding-top",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"space-between",Key:"justify-content",},gxscene.Op{Code:gxscene.OpAttr,Arg:"0.5",Key:"border-bottom-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#cccccc",Key:"border-bottom-color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"6",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#e8f0fe",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"12",Key:"margin-right",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"16",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#333333",Key:"color",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"12",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#999999",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"4",Key:"margin-top",},gxscene.Op{Code:gxscene.OpDynChild,Slot:1,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:2,}, func() any{ return n }, func() any{ return c })
}

// Build_shop_list_view 商品列表页：4 行商品，每行带底部分隔线。
 func Build_shop_list_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f5f5f5",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"padding-top",},gxscene.Op{Code:gxscene.OpComp,Arg:"FoodRow",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"FoodRow",Slot:1,},gxscene.Op{Code:gxscene.OpComp,Arg:"FoodRow",Slot:2,},gxscene.Op{Code:gxscene.OpComp,Arg:"FoodRow",Slot:3,},gxscene.Op{Code:gxscene.OpClose,},},N:4,}, func() any{ return FoodRow(gxscene.Props{"name":"苹果","calory":"52 千卡/100克","handler":func() any{ return handler },}) }, func() any{ return FoodRow(gxscene.Props{"name":"香蕉","calory":"89 千卡/100克","handler":func() any{ return handler },}) }, func() any{ return FoodRow(gxscene.Props{"name":"鸡胸肉","calory":"165 千卡/100克","handler":func() any{ return handler },}) }, func() any{ return FoodRow(gxscene.Props{"name":"西兰花","calory":"34 千卡/100克","handler":func() any{ return handler },}) })
}
