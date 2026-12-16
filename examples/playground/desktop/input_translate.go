// 桌面输入翻译层（V2 rustbackend）：把 Rust 原始事件转成 gox-core
// ConnectedEditor 的动作命令，编辑器语义/命中/剪贴板全部由组件库接管。
//
// 本文件现在只剩三类"应用特有"的薄逻辑：
//  1. 多击计数（winit 无原生 dblclick，400ms 同点位模拟 2/3 击）；
//  2. 拖拽选区标志位（pointer_down 置位、pointer_up 复位）；
//  3. 普通按钮/组件的 onClick 冒泡（编辑器内点击由 ConnectedEditor 消费）。
//
// 文本编辑、光标定位、选词选行、方向键、滚动全部不再手写——这是
// "core 预制好、用的人只挂回调" 的落点。
package main

import (
	"strings"
	"sync"
	"time"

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
	// 多击计数（双击选词/三击选行）：400ms 内同点位连续按下。
	clickTime  time.Time
	clickX     float64
	clickY     float64
	clickCount int
	// 拖拽选区：pointer_down 命中编辑器后置位，pointer_up 复位。
	dragging bool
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
	return &inputBridge{win: win, app: app, ed: ed}
}

// dispatch 是 SetDispatcher 的入口：所有编辑器输入统一转成 EditorCommand
// 喂给 ConnectedEditor；非编辑器事件（普通点击冒泡）单独处理。
func (b *inputBridge) dispatch(ev rb.InputEvent) {
	// 编辑器事件（文本/命中/导航/换行/运行）优先，一条命令一个入口。
	if cmd, ok := rb.ToEditorCommand(ev); ok {
		b.applyEditorCommand(ev, cmd)
		return
	}
	switch ev.Kind {
	case "pointer_move":
		b.handlePointerMove(ev)
	case "pointer_up":
		b.dragging = false
	case "wheel":
		// 编辑器虚拟滚动（容器滚动由渲染端自治，不会到达这里）。
		// Rust y 正=向上滚，取负转成"向下为正行数"。
		ui.EditorScrollLines(-float64(ev.Y) * 3)
	case "click":
		b.onClick(ev)
	default:
		// focus / ime_enabled 等：非编辑命令忽略。
	}
}

// applyEditorCommand 处理编辑器命令：多击计数与拖拽标志在这里补，
// 其余（命中定位/选词选行/光标移动/文本编辑）全交给 ConnectedEditor。
func (b *inputBridge) applyEditorCommand(ev rb.InputEvent, cmd widgets.EditorCommand) {
	if cmd.Kind == widgets.EditorCmdPointer {
		b.updateClickCount(ev)
		cmd.Detail = b.clickCount
		if b.clickCount == 1 {
			b.dragging = true
		}
		// Shift+点击扩展选区，交给 core 的 ExtendTo。
		if strings.Contains(ev.Mods, "shift") {
			cmd.Kind = widgets.EditorCmdPointerSel
		}
	}
	b.ed.OnEvent(cmd)
	// 点击任意处聚焦编辑器（focus 是 editor.gx 里的 sig）。
	if cmd.Kind == widgets.EditorCmdPointer || cmd.Kind == widgets.EditorCmdPointerSel {
		ui.EditorFocus()
	}
}

// updateClickCount 400ms 内同点位连续按下累加，模拟 dblclick/tripleclick。
func (b *inputBridge) updateClickCount(ev rb.InputEvent) {
	now := time.Now()
	px, py := float64(ev.X), float64(ev.Y)
	if !strings.Contains(ev.Mods, "shift") &&
		now.Sub(b.clickTime) < 400*time.Millisecond &&
		abs(px-b.clickX) < 6 && abs(py-b.clickY) < 6 {
		b.clickCount++
	} else {
		b.clickCount = 1
	}
	b.clickTime, b.clickX, b.clickY = now, px, py
}

// handlePointerMove 供 main 的 pointer_move 分支调用：拖拽时扩展选区。
func (b *inputBridge) handlePointerMove(ev rb.InputEvent) {
	if !b.dragging {
		return
	}
	b.ed.OnEvent(widgets.EditorCommand{
		Kind:   widgets.EditorCmdPointer,
		X:      float64(ev.X),
		Y:      float64(ev.Y),
		Detail: 1,
		Shift:  true, // 拖拽等价 Shift 扩展选区
	})
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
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
