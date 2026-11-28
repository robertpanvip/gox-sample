// Calculator 界面 —— 移植自 React Native Windows 官方示例 App.tsx 的 render()。
// 布局属性逐项对齐 RN StyleSheet：
//   container: {flex:1, backgroundColor:'#dddddd'}
//   textRow:   {padding:5, alignItems:'flex-end'}
//   text:      {padding:5, fontSize:36}
//   buttonRow: {flex:1, flexDirection:'row'}
//   button:    {flex:1, justifyContent:'center', alignItems:'center',
//               backgroundColor:'#eeeeee', borderWidth:1, borderColor:'#dddddd'}
//   buttonText:{fontSize:18}
// 数字键额外 buttonNumeric: {backgroundColor:'#fcfcfc'}。
//
// GX 书写约定：组件名大写开头（<CalcButton/>），原生标签小写（<div/>）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// is_numeric_name 对齐 RN !isNaN(Number(name))：纯数字按钮名。
func is_numeric_name(s string) bool {
    if s == "" { return false }
    for _, r := range s {
        if r < '0' || r > '9' { return false }
    }
    return true
}

// CalcButton 对齐 RN class CalcButton：TouchableHighlight(样式 button + 数字键变体) + Text。
// onPress 回调经 props.onPress 回传按钮名（GX 用 gxscene.Handler 事件包装）。
 func CalcButton(props gxscene.Props) *gxscene.Instance {
    label := gxscene.Get[string](props, "label")
    on_press := gxscene.Get[gxscene.Handler](props, "onPress")
    bg := "#eeeeee"
    if is_numeric_name(label()) {
        bg = "#fcfcfc"
    }
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"justify-content",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"bg",Slot:0,},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#dddddd",Key:"border-color",},gxscene.Op{Code:gxscene.OpEvent,Key:"onClick",Slot:1,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"18",Key:"font-size",},gxscene.Op{Code:gxscene.OpDynChild,Slot:2,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return bg }, func() any{ return on_press }, func() any{ return label() })
}

// build_calc_view 构建与 RN render() 一一对应的场景树。
// display: 当前显示文本；on_press: 按钮回调（由调用方包成 gxscene.Handler）。
 func Build_calc_view(display string, on_press gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"column",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#dddddd",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"640",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"400",Key:"width",},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"5",Key:"padding",},gxscene.Op{Code:gxscene.OpAttr,Arg:"flex-end",Key:"align-items",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"5",Key:"padding",},gxscene.Op{Code:gxscene.OpAttr,Arg:"36",Key:"font-size",},gxscene.Op{Code:gxscene.OpDynChild,Slot:0,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:1,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:2,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:3,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:4,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:5,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:6,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:7,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:8,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:9,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:10,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:11,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:12,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:13,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:14,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:15,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:16,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:17,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:18,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:19,},gxscene.Op{Code:gxscene.OpComp,Arg:"CalcButton",Slot:20,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:21,}, func() any{ return display }, func() any{ return CalcButton(gxscene.Props{"label":"CE","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"C","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"⌫","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"÷","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"7","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"8","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"9","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"×","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"4","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"5","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"6","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"−","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"1","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"2","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"3","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"+","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"±","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"0","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":".","onPress":func() any{ return on_press },}) }, func() any{ return CalcButton(gxscene.Props{"label":"=","onPress":func() any{ return on_press },}) })
}
