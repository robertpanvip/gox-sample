package d01

import Signal "github.com/robertpanvip/gox-core/runtime/signal"

import (
	scene "github.com/robertpanvip/gox-core/runtime/scene"
)

// sig 声明 + 裸读（编译器自动补 ()）
var name = Signal.New("GX")

func View() *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpChildText, Arg: "Hello, "}, scene.Op{Code: scene.OpDynChild, Slot: 0}, scene.Op{Code: scene.OpChildText, Arg: "!"}, scene.Op{Code: scene.OpClose}}, N: 1}, func() any { return name() })
}
