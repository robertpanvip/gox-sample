// 卡片横向内缩 —— 移植自 cavos-labs/cavos-mobile 的真实 RN 写法：
//   app/Investments.js:437 scrollView: { flex:1, marginHorizontal: moderateScale(10) }
//   app/Send.js:955 summaryDivider: { height:1, marginVertical: verticalScale(12) }
// 全 App 共 14 处 marginHorizontal/marginVertical。GX 三端此前只支持逐边 margin，
// RN 的横/纵简写被静默忽略，导致 scrollView 贴边、分割线无上下间距。
// 本样本用深底 + 亮色卡片让 margin 生效前后一眼可见：
//   - 无 margin：卡片贴左边界（x=0）
//   - margin-horizontal=20：卡片左右各内缩 20（x=20）
//   - margin-vertical=16 的堆叠：两张卡片之间出现 16px 间隔
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// InsetRow 一行对照：左侧标签 + 带指定 margin 的亮色卡片。
 func InsetRow(props gxscene.Props) *gxscene.Instance {
    label := gxscene.Get[string](props, "label")
    mg := gxscene.Get[string](props, "margin-horizontal")
    mv := gxscene.Get[string](props, "margin-vertical")
    l, mh, mrr := label(), mg(), mv()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"column",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpAttr,Arg:"320",Key:"width",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"13",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#cbd5e1",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"6",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"320",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"52",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#1e293b",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"flex-start",Key:"align-items",},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"280",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"52",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"linear-gradient(90deg, #f59e0b 0%, #ec4899 100%)",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"10",Key:"border-radius",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"margin-horizontal",Slot:1,},gxscene.Op{Code:gxscene.OpDynAttr,Key:"margin-vertical",Slot:2,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return l }, func() any{ return mh }, func() any{ return mrr })
}

// Build_margin_card_inset_view 三组对照，验证 margin 横/纵简写真实参与布局。
 func Build_margin_card_inset_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#0f172a",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding-left",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"padding-top",},gxscene.Op{Code:gxscene.OpComp,Arg:"InsetRow",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"InsetRow",Slot:1,},gxscene.Op{Code:gxscene.OpComp,Arg:"InsetRow",Slot:2,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return InsetRow(gxscene.Props{"label":"无 margin（卡片贴边）","margin-horizontal":"0","margin-vertical":"0","handler":func() any{ return handler },}) }, func() any{ return InsetRow(gxscene.Props{"label":"margin-horizontal=20（左右内缩）","margin-horizontal":"20","margin-vertical":"0","handler":func() any{ return handler },}) }, func() any{ return InsetRow(gxscene.Props{"label":"margin-horizontal=20 + margin-vertical=16","margin-horizontal":"20","margin-vertical":"16","handler":func() any{ return handler },}) })
}
