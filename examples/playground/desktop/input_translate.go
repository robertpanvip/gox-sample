// 桌面输入翻译层（V2 rustbackend）：把 Rust 原始事件转成 gox-core
// ConnectedEditor 的动作命令，编辑器语义/命中/剪贴板全部由组件库接管。
//
// 本文件现在只剩两类"应用特有"的薄逻辑：
//  1. 多击计数（winit 无原生 dblclick，400ms 同点位模拟 2/3 击）；
//  2. 普通按钮/组件的 onClick 冒泡（编辑器内点击由 ConnectedEditor 消费）。
//
// 文本编辑、光标定位、选词选行、拖拽状态机、方向键、滚动全部不再手写——
// 拖拽由 ConnectedEditor 内部维护（down 起锚 / move 扩展 / up 复位），
// app 不再持有 dragging 标志。这是"core 预制好、用的人只挂回调"的落点。
package main

import (
	"sync"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/widgets"
	"github.com/robertpanvip/gox-playground/ui"
)

// inputBridge 只保留应用特有的交互状态，编辑语义交给 ed（ConnectedEditor）。
type inputBridge struct {
	win *rb.Window
	app *app.App
	ed  *widgets.ConnectedEditor
	mu  sync.Mutex
	// 连击计数（双击选词/三击选行）：与单行 Input 共用 backend HitTranslator。
	hit *rb.HitTranslator
}

// newInputBridge 组装自接管编辑器：注入行盒来源（渲染端行盒）+ 平台能力（剪贴板），
// 包住 ui.Ed() 这个全局 EditorState，保证渲染与编辑是同一份状态。
func newInputBridge(app *app.App, win *rb.Window) *inputBridge {
	env := widgets.TextCommandEnv{
		ClipboardGet: rb.ClipboardGet,
		ClipboardSet: func(s string) { rb.ClipboardSet(s) },
		Escape:       func() { ui.EditorClearPreedit(); ui.EditorClearSelection() },
	}
	ed := widgets.NewConnectedEditorWithState(ui.Ed(), rb.EditorLineBoxes(win), env)
	ed.SetOnRun(ui.TriggerRun) // Ctrl+Enter 运行：应用回调，组件不碰
	return &inputBridge{win: win, app: app, ed: ed, hit: rb.NewHitTranslator()}
}

// dispatch 是 SetDispatcher 的入口：所有编辑器输入统一转成 EditorCommand
// 喂给 ConnectedEditor；非编辑器事件（普通点击冒泡）单独处理。
func (b *inputBridge) dispatch(ev rb.InputEvent) {
	// 编辑器事件（文本/命中/导航/换行/运行）优先，一条命令一个入口。
	// 连击计数由共享 HitTranslator 在 ToEditorCommand 内统一计算（与单行 Input 同语义）。
	if cmd, ok := b.hit.ToEditorCommand(ev); ok {
		b.applyEditorCommand(ev, cmd)
		return
	}
	switch ev.Kind {
	case "wheel":
		// 编辑器虚拟滚动（容器滚动由渲染端自治，不会到达这里）。
		// Rust y 正=向上滚，取负转成"向下为正行数"。
		ui.EditorScrollLines(-float64(ev.Y) * 3)
	case "click":
		b.onClick(ev)
	default:
		// focus / ime_enabled 等：非编辑命令忽略。
		// pointer_down/move/up 已由 ToEditorCommand 转成编辑器命令走上面的分支。
	}
}

// applyEditorCommand 把编辑器命令交给 ConnectedEditor。
// 命中定位/选词选行/拖拽状态机/光标移动/文本编辑全在 core；连击计数由
// 共享 HitTranslator 在 dispatch 阶段写入 cmd.Detail；Shift 由 ToEditorCommand 透传。
func (b *inputBridge) applyEditorCommand(ev rb.InputEvent, cmd widgets.EditorCommand) {
	b.ed.OnEvent(cmd)
	// 点击任意处聚焦编辑器（focus 是 editor.gx 里的 sig）。
	if cmd.Kind == widgets.EditorCmdPointer {
		ui.EditorFocus()
	}
}

// onClick：Rust 端命中派发（带 NodeID 的 onClick）→ 冒泡到场景树。
// 编辑器内点击已由 pointer_down 路径经 ConnectedEditor 消费，这里只覆盖普通组件。
func (b *inputBridge) onClick(ev rb.InputEvent) {
	if ev.NodeID == "" || b.app == nil {
		return
	}
	root := b.app.Instance().Root()
	if n := findNodeIn(root, ev.NodeID); n != nil {
		n.DispatchBubble("onClick", scene.EventContext{
			Raw: "rust-pointer",
			Synthetic: &scene.SyntheticEvent{
				Type:          scene.EvClick,
				NativeName:    "onClick",
				Target:        n,
				CurrentTarget: n,
				X:             float64(ev.X),
				Y:             float64(ev.Y),
			},
		})
	}
}

// findNodeIn 在场景树按 NodeID 找节点。
func findNodeIn(n *scene.Node, id string) *scene.Node {
	if n == nil {
		return nil
	}
	if n.ID.String() == id {
		return n
	}
	for _, c := range n.Children {
		if hit := findNodeIn(c, id); hit != nil {
			return hit
		}
	}
	return nil
}
