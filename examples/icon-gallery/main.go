// Gox 图标画廊 —— 具名矢量图标组件集 showcase。
// 用 GX 语言编写，展示 widgets 组件库预制的具名图标组件（IconXxx）与全部内置图标。
//
// 演示两点：
//  1. 具名组件强类型用法：<widgets.iconHouse size="24" tone="blue"/>（源码小写，
//     编译器 upperFirst 还原为 widgets.IconHouse）；
//  2. 全量图标网格：<For each={names}> + 通用 <widgets.icon name={name}/> 遍历
//     runtime/icon.Names() 的全部内置图标名。
//
// 全部图标走 host SVG 解析 → canvas 矢量指令 → 各后端矢量绘制，放大不失真、零位图。
// 本示例用 headless app 后端，无需 GUI 即可编译运行验证场景树构建。
// 转译：gox build examples/icon-gallery/app.gx -o main.go && go run .
package main

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
	"fmt"
	app "github.com/robertpanvip/gox-core/runtime/app"
	gxicon "github.com/robertpanvip/gox-core/runtime/icon"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

// NamedDemo 具名组件演示行：直接以组件形式引用预制图标，size/color/tone 由 props 决定。
func NamedDemo(props scene.Props) *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "row", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "18", Key: "gap"}, scene.Op{Code: scene.OpAttr, Arg: "center", Key: "align"}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconHouse", Slot: 0}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconSearch", Slot: 1}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconHeart", Slot: 2}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconStar", Slot: 3}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconGear", Slot: 4}, scene.Op{Code: scene.OpComp, Arg: "widgets.iconBolt", Slot: 5}, scene.Op{Code: scene.OpClose}}, N: 6}, func() any { return widgets.IconHouse(widgets.IconProps{Size:"28",Tone:Signal.New("blue"),Name:Signal.New(""),Src:Signal.New(""),Color:Signal.New(""),}) }, func() any { return widgets.IconSearch(widgets.IconProps{Size:"28",Tone:Signal.New("primary"),Name:Signal.New(""),Src:Signal.New(""),Color:Signal.New(""),}) }, func() any { return widgets.IconHeart(widgets.IconProps{Size:"28",Color:Signal.New("#ff453a"),Name:Signal.New(""),Src:Signal.New(""),Tone:Signal.New(""),}) }, func() any { return widgets.IconStar(widgets.IconProps{Size:"28",Tone:Signal.New("orange"),Name:Signal.New(""),Src:Signal.New(""),Color:Signal.New(""),}) }, func() any { return widgets.IconGear(widgets.IconProps{Size:"28",Tone:Signal.New("primary"),Name:Signal.New(""),Src:Signal.New(""),Color:Signal.New(""),}) }, func() any { return widgets.IconBolt(widgets.IconProps{Size:"28",Tone:Signal.New("yellow"),Name:Signal.New(""),Src:Signal.New(""),Color:Signal.New(""),}) })
}

func main() {
	// 显式类型注解，让 <For> 推断 ForGetterOf[string]（否则外部函数返回值退化为 any）。
	var names []string = gxicon.Names()

	app, err := app.Open(app.WindowConfig{Title: "Gox Icon Gallery", Width: 980, Height: 760})
	if err != nil {
		panic(err)
	}
	defer app.Close()

	// 头部 + 具名演示 + 全量网格。网格每项 = 图标 + 名称文本。
	app.Render(func() any {
		return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#1c1c1e", Key: "bg"}, scene.Op{Code: scene.OpAttr, Arg: "24", Key: "padding"}, scene.Op{Code: scene.OpAttr, Arg: "column", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "16", Key: "gap"}, scene.Op{Code: scene.OpAttr, Arg: "760", Key: "height"}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "column", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "6", Key: "gap"}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#ffffff", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "26", Key: "font-size"}, scene.Op{Code: scene.OpAttr, Arg: "bold", Key: "weight"}, scene.Op{Code: scene.OpChildText, Arg: "Gox Icon Gallery"}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#98989f", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "13", Key: "font-size"}, scene.Op{Code: scene.OpDynChild, Slot: 0}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 1}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 2}, scene.Op{Code: scene.OpClose}}, N: 3}, func() any { return fmt.Sprint(len(names)) + " 个内置矢量图标 · 组件库预制具名组件" }, func() any {
			return widgets.Card(widgets.CardProps{Title: Signal.New("NAMED COMPONENTS"), Tone: Signal.New("primary"), Width: Signal.New("932"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "NamedDemo", Slot: 0}, scene.Op{Code: scene.OpClose}}, N: 1}, func() any { return NamedDemo(scene.Props{}) }), Padding: "16"})
		}, func() any {
			return widgets.Card(widgets.CardProps{Title: Signal.New("ALL ICONS"), Tone: Signal.New("info"), Width: Signal.New("932"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "row", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "12", Key: "gap"}, scene.Op{Code: scene.OpAttr, Arg: "wrap", Key: "flex-wrap"}, scene.Op{Code: scene.OpAttr, Arg: "900", Key: "width"}, scene.Op{Code: scene.OpFor, Slot: 0}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 1}, scene.ForGetterOf[string](func() []string { return names }, nil, func(name string) *scene.Instance {
				return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "column", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "4", Key: "gap"}, scene.Op{Code: scene.OpAttr, Arg: "center", Key: "align"}, scene.Op{Code: scene.OpAttr, Arg: "88", Key: "width"}, scene.Op{Code: scene.OpAttr, Arg: "8", Key: "padding"}, scene.Op{Code: scene.OpComp, Arg: "widgets.icon", Slot: 0}, scene.Op{Code: scene.OpElem, Arg: "span"}, scene.Op{Code: scene.OpAttr, Arg: "#98989f", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "10", Key: "font-size"}, scene.Op{Code: scene.OpDynChild, Slot: 1}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 2}, func() any {
					return widgets.Icon(widgets.IconProps{Name:Signal.Computed(func() string { return name }),Size:"24",Color:Signal.New("#0a84ff"),Src:Signal.New(""),Tone:Signal.New(""),})
				}, func() any { return name })
			})), Padding: "16"})
		})
	})
}
