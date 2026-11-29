// RN Profile 卡片界面 —— 对齐 RN 常见的圆形头像写法：
//   <Image style={{width:80, height:80, borderRadius:40}} />  或 CSS border-radius:"50%"
// 圆形头像是 border-radius 百分比的高频场景：Web 浏览器原生支持 "50%"，
// Skia 的 propNum / Rust 的 parse_px 不认 %（修复前退化成直角方块）。
package main

import gxscene "github.com/robertpanvip/gox-core/runtime/scene"

// Avatar 圆形头像：正方形盒子 + border-radius:50%（RN borderRadius 用数值时等价 width/2）。
 func Avatar(props gxscene.Props) *gxscene.Instance {
    url := gxscene.Get[string](props, "url")
    u := url()
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"96",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"96",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"50%",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#4a90d9",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"3",Key:"border-width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"border-color",},gxscene.Op{Code:gxscene.OpElem,Arg:"img",},gxscene.Op{Code:gxscene.OpDynAttr,Key:"src",Slot:0,},gxscene.Op{Code:gxscene.OpAttr,Arg:"96",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"96",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"50%",Key:"border-radius",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return u })
}

// Build_profile_view 个人资料卡片：圆形头像 + 用户名 + 副标题。
 func Build_profile_view(handler gxscene.Handler) *gxscene.Instance {
    return gxscene.Render(gxscene.Template{Ops:[]gxscene.Op{gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"1",Key:"flex",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#f2f4f7",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"justify-content",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding",},gxscene.Op{Code:gxscene.OpElem,Arg:"div",},gxscene.Op{Code:gxscene.OpAttr,Arg:"280",Key:"width",},gxscene.Op{Code:gxscene.OpAttr,Arg:"220",Key:"height",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#ffffff",Key:"bg",},gxscene.Op{Code:gxscene.OpAttr,Arg:"16",Key:"border-radius",},gxscene.Op{Code:gxscene.OpAttr,Arg:"center",Key:"align-items",},gxscene.Op{Code:gxscene.OpAttr,Arg:"24",Key:"padding",},gxscene.Op{Code:gxscene.OpComp,Arg:"Avatar",Slot:0,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"22",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"bold",Key:"font-weight",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#222222",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"16",Key:"margin-top",},gxscene.Op{Code:gxscene.OpChildText,Arg:"Alex Chen",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpElem,Arg:"span",},gxscene.Op{Code:gxscene.OpAttr,Arg:"14",Key:"font-size",},gxscene.Op{Code:gxscene.OpAttr,Arg:"#888888",Key:"color",},gxscene.Op{Code:gxscene.OpAttr,Arg:"6",Key:"margin-top",},gxscene.Op{Code:gxscene.OpChildText,Arg:"React Native Developer",},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},gxscene.Op{Code:gxscene.OpClose,},},N:1,}, func() any{ return Avatar(gxscene.Props{"url":"","handler":func() any{ return handler },}) })
}
