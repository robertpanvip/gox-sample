// Todo 列表界面 —— 对齐 RN Todo（SudarshanGiri/todo-app）的完成项样式：
//   未完成项：普通文本
//   完成项：textDecorationLine:"line-through"（Web 标准 text-decoration:line-through）
// 这是三端 text-decoration 支持的对比样本：Web 浏览器原生，Skia/Rust 需自画删除线。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// TodoRow 单行：对齐 RN 的 TouchableOpacity + Text，完成项加删除线。
// props: text, decoration ("line-through" / ""), color
 func TodoRow(props gxscene.Props) *gxscene.Instance {
    text := gxscene.Get[string](props, "text")
    decoration := gxscene.Get[string](props, "decoration")
    color := gxscene.Get[string](props, "color")

    t := text()
    d := decoration()
    c := color()
    if c == "" { c = "#222222" }

    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"300",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"44",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"12",Key:"padding",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#dddddd",Key:"border-color",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"text-decoration",Slot:0,},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"16",Key:"font-size",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"color",Slot:1,},gxscene.Op{Code:gxscene.OpDynChild,Slot:2,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return d }, func() any{ return c }, func() any{ return t })
}

// Build_todo_view 整页：标题 + 若干行（含完成项删除线）。
// 演示两行：一行未完成（buy milk）、一行完成（write tests，带删除线）。
 func Build_todo_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f7f7f7",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"justify-content",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"padding",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"28",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"bold",Key:"font-weight",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#333333",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"Todo List",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpComp,Arg:"TodoRow",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"TodoRow",Slot:1,},gxscene.Op{Code:gxscene.OpClose,},},N:2,}, func() any{ return TodoRow(gxscene.Props{"text":"buy milk","decoration":"","color":"#222222","handler":func() any{ return handler },}) }, func() any{ return TodoRow(gxscene.Props{"text":"write tests","decoration":"line-through","color":"#888888","handler":func() any{ return handler },}) })
}
