// 井字棋界面 —— 对齐 tncasimiro/TicTacToe-ReactNative 的 style.js：
//   container: flex:1 / align-items:center / justify-content:center / padding:20 / bg #f2f2f2
//   titulo: font-size 32 / bold / #333 / margin-bottom 20
//   mensagem: font-size 20 / #555 / margin-bottom 20
//   tabuleiro: width/height 300 / row / flex-wrap:wrap / border 3 / radius 15 / bg #fff
//   celula: width/height 33.3% / border 1 / #bbb / center / center
//   textoCelula: font-size 40 / bold；X=#d9534f 红，O=#0275d8 蓝
// 棋盘/格子的百分比尺寸正是 RN 标准写法，也是 GX 百分比宽度 bug 的复现点。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// Cell 格子组件：对齐 RN celula + textoCelula/textoX/textoO。
// props: mark ("" / "X" / "O"), color, handler
 func Cell(props gxscene.Props) *gxscene.Instance {
    mark := gxscene.Get[string](props, "mark")
    color := gxscene.Get[string](props, "color")
    handler := gxscene.Get[gxscene.Handler](props, "handler")

    m := mark()
    // 演示模式：初始空棋盘显示 "X" 占位，便于可视化验证 3×3 百分比网格布局
    // （桌面截图证实 9 格等宽排列）。真实交互时 Go 侧注入实际 mark。
    if m == "" { m = "X" }
    c := color()
    if c == "" { c = "#333333" }

    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"33.3%",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"33.3%",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#bbbbbb",Key:"border-color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"justify-content",},gxscene.Op{Code:gxscene.OpEvent,Key:"onClick",Slot:0,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"40",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"bold",Key:"font-weight",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"color",Slot:1,},gxscene.Op{Code:gxscene.OpDynChild,Slot:2,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:3,}, func() any{ return handler }, func() any{ return c }, func() any{ return m })
}

// Build_tictactoe_view 整页：标题 + 提示 + 3×3 棋盘。
// 棋盘 div 内联（不用自定义组件嵌套，避免 GX 组件参数传递限制），
// 对齐 RN container 居中布局 + tabuleiro flex-wrap:wrap。
 func Build_tictactoe_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f2f2f2",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"justify-content",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"padding",},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"32",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"bold",Key:"font-weight",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#333333",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"Jogo da Velha",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#555555",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"20",Key:"margin-bottom",},gxscene.Op{Code:gxscene.OpChildText,Arg:"Vez do jogador X",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"300",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"300",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"row",Key:"flex-direction",},gxscene.Op{Code:gxscene.OpAttr,Arg:"wrap",Key:"flex-wrap",},gxscene.Op{Code:gxscene.OpAttr,Arg:"3",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#444444",Key:"border-color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"15",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:0,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:1,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:2,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:3,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:4,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:5,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:6,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:7,},gxscene.Op{Code:gxscene.OpComp,Arg:"Cell",Slot:8,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:9,}, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) }, func() any{ return Cell(gxscene.Props{"mark":"","color":"#333333","handler":func() any{ return handler },}) })
}
