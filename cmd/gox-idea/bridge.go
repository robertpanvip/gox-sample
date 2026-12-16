// bridge.go —— V2 输入翻译层（ideBridge）。
//
// phase4 迁移把 gox-idea 从模块内 skia/GLFW 装配切到 rustbackend（Host 唯一
// UI Loop），原 glwindow.go 承担的"原始输入 → GX 编辑命令/节点事件"翻译职责
// 由本文件接手：消费 rb.Window.SetDispatcher 派发的 InputEvent，语义与旧
// GLFW 装配层逐条对齐（点击定位、双击选词、三击选行、shift 扩选、拖拽选区、
// 分隔条拖动、快捷键、IME、滚轮），编辑逻辑仍全部在 ui/editor 层，本文件
// 零业务逻辑。
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	rb "github.com/gox-projects/gox-backend/rust/go"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/widgets"
	"github.com/robertpanvip/gox-idea/ui"
)

// gxAppIface 是 bridge 依赖的应用窄接口（*app.App 满足）。
type gxAppIface interface {
	Instance() *scene.Instance
	// FlushInteractive 在离散交互事件处理末尾同步提交已预约的帧，
	// 消除「点下去慢一拍」（signal 重绘走 FrameClock 排队、active 走 winit
	// request_redraw，两者错开一帧）。无变化时内部 no-op。
	FlushInteractive()
}

type ideBridge struct {
	app      gxAppIface
	win      *rb.Window
	rerender func() // 分隔条拖拽后的完整重绘回调（main 注入）

	// 分隔条拖拽状态
	splitDrag   bool
	splitAxis   string // "v" | "h"
	splitStartX float32
	splitStartY float32
	splitStartW int
	splitStartH int

	// 编辑器拖拽选区状态
	dragging bool

	// 双击/三击模拟（V2 无 dblclick 事件：400ms 内同点位连续按下计数）
	clickTime  time.Time
	clickX     float32
	clickY     float32
	clickCount int

	// DEV 热更新：源码变化后防抖自动重跑（解释+重建预览，不重新 build）。
	devMode        bool
	devArmed       bool
	devLastSrc     string
	devReloadTimer *time.Timer

	// ed 是自接管编辑器控制器：文本语义/命中/剪贴板全在 core，本层只喂命令。
	ed *widgets.ConnectedEditor
}

// newIdeBridge 组装自接管编辑器：注入行盒来源 + 平台能力，包住 ui.Ed()，
// 保证渲染与编辑同一份状态。Ctrl+Enter 运行是应用回调，交给 ConnectedEditor。
func newIdeBridge(app gxAppIface, win *rb.Window) *ideBridge {
	env := widgets.TextCommandEnv{
		ClipboardGet: rb.ClipboardGet,
		ClipboardSet: func(s string) { rb.ClipboardSet(s) },
		Escape:       func() { ui.Ed().ClearPreedit(); ui.Ed().ClearSelection() },
	}
	ed := widgets.NewConnectedEditorWithState(ui.Ed(), rb.EditorLineBoxes(win), env)
	ed.SetOnRun(ui.TriggerRun)
	return &ideBridge{app: app, win: win, ed: ed}
}

// dispatch 实现 rb.Window.SetDispatcher 的回调签名，在 Host 事件泵内同步调用。
func (b *ideBridge) dispatch(ev rb.InputEvent) {
	// 分隔条拖拽优先于编辑器（pointer 事件先判断 splitter，抢占则本轮不喂编辑器）。
	splitterClaimed := false
	if ev.Kind == "pointer_down" || ev.Kind == "pointer_move" || ev.Kind == "pointer_up" {
		if b.handleSplitter(ev) {
			splitterClaimed = true
		}
	}

	if !splitterClaimed {
		// 编辑器输入统一转成 EditorCommand 喂给 ConnectedEditor。
		if cmd, ok := rb.ToEditorCommand(ev); ok {
			b.applyEditorCommand(ev, cmd)
		} else {
			switch ev.Kind {
			case "pointer_move":
				if b.dragging {
					b.ed.OnEvent(widgets.EditorCommand{
						Kind:   widgets.EditorCmdPointer,
						X:      float64(ev.X),
						Y:      float64(ev.Y),
						Detail: 1,
						Shift:  true,
					})
				}
			case "pointer_up":
				b.dragging = false
			case "click":
				b.onClick(ev)
			case "wheel":
				// winit 约定 y 正=向上滚，取负转"向下为正行数"。
				ui.EditorScrollLines(-float64(ev.Y) * 3)
			}
		}
	}
	// 离散交互事件处理完毕：把本轮 signal 变化预约的帧当场同步提交，
	// 与 Rust 端 active/hover 的 request_redraw 汇入同一轮 RedrawRequested，
	// 消除「点下去慢一拍」。pointer_move 高频但仅在拖拽写 signal 时才有 pending，
	// 无变化时 FlushInteractive 是 no-op，不破坏静止零绘制。
	if b.app != nil {
		b.app.FlushInteractive()
	}

	// DEV 热更新：源码文本变化（覆盖键入/IME/粘贴/撤销/退格等全部编辑路径）
	// 防抖后自动重跑解释。首帧把当前源码作为基线，避免一进 DEV 就误触发。
	if b.devMode {
		src := ui.EditorText()
		if !b.devArmed {
			b.devArmed = true
			b.devLastSrc = src
		} else if src != b.devLastSrc {
			b.devLastSrc = src
			b.scheduleDevReload()
		}
	}
}

// scheduleDevReload 防抖调度 DEV 热更新。定时器回调经 win.Post 回到 UI 线程，
// 保证解释与 app.Render 的线程亲和（与手动 Run 同一条链路）。
// 连续编辑只会在停手 350ms 后触发一次，避免每敲一个键就重建整棵树。
func (b *ideBridge) scheduleDevReload() {
	if !b.devMode || b.win == nil {
		return
	}
	if b.devReloadTimer != nil {
		b.devReloadTimer.Stop()
	}
	b.devReloadTimer = time.AfterFunc(350*time.Millisecond, func() {
		_ = b.win.Post(func() { ui.TriggerDevRun() })
	})
}

// ---- 鼠标 ----

// handleSplitter 处理分隔条拖拽（优先于编辑器）。返回 true 表示本事件被分隔条消费。
// pointer_down 起拖、pointer_move 更新尺寸、pointer_up 结束。
func (b *ideBridge) handleSplitter(ev rb.InputEvent) bool {
	px, py := ev.X, ev.Y
	if ev.Kind == "pointer_down" {
		if !isLeft(ev) {
			return false
		}
		if axis, ok := b.splitterAt(px, py); ok {
			b.splitDrag = true
			b.splitAxis = axis
			b.splitStartX, b.splitStartY = px, py
			if axis == "v" {
				b.splitStartW = ui.LayoutProjectW()
			} else {
				b.splitStartH = ui.LayoutTerminalH()
			}
			ui.SetSplitDragging(true)
			return true
		}
		return false
	}
	if ev.Kind == "pointer_move" && b.splitDrag {
		if b.splitAxis == "v" {
			ui.SetLayoutProjectW(b.splitStartW + int(ev.X-b.splitStartX))
		} else {
			// 终端在下方：向上拖(y 减小)增大高度，故取负号。
			ui.SetLayoutTerminalH(b.splitStartH - int(ev.Y-b.splitStartY))
		}
		if b.rerender != nil {
			b.rerender()
		}
		return true
	}
	if ev.Kind == "pointer_up" && b.splitDrag {
		b.splitDrag = false
		ui.SetSplitDragging(false)
		if b.rerender != nil {
			b.rerender()
		}
		return true
	}
	return false
}

// applyEditorCommand 处理编辑器命令：多击计数、拖拽标志在这里补，
// 命中定位/选词选行/文本编辑/光标移动全交给 ConnectedEditor。
func (b *ideBridge) applyEditorCommand(ev rb.InputEvent, cmd widgets.EditorCommand) {
	switch cmd.Kind {
	case widgets.EditorCmdPointer:
		b.updateClickCount(ev)
		cmd.Detail = b.clickCount
		if b.clickCount == 1 && isLeft(ev) {
			b.dragging = true
		}
		if hasMod(ev, "shift") {
			cmd.Kind = widgets.EditorCmdPointerSel
		}
	case widgets.EditorCmdPointerSel:
		// pointer_move 拖拽：已是扩展选区命令。
	}
	b.ed.OnEvent(cmd)
	if cmd.Kind == widgets.EditorCmdPointer || cmd.Kind == widgets.EditorCmdPointerSel {
		ui.EditorFocus()
	}
}

// updateClickCount 400ms 内同点位连续按下累加，模拟 dblclick/tripleclick。
func (b *ideBridge) updateClickCount(ev rb.InputEvent) {
	px, py := ev.X, ev.Y
	now := time.Now()
	if !hasMod(ev, "shift") &&
		now.Sub(b.clickTime) < 400*time.Millisecond &&
		math.Abs(float64(px-b.clickX)) < 6 && math.Abs(float64(py-b.clickY)) < 6 {
		b.clickCount++
	} else {
		b.clickCount = 1
	}
	b.clickTime, b.clickX, b.clickY = now, px, py
}

func (b *ideBridge) onClick(ev rb.InputEvent) {
	// 点击任意处即聚焦编辑器（焦点是 editor.gx 里的 sig，由 GX 命令管理）。
	ui.EditorFocus()
	node := b.findNode(ev.NodeID)
	if node == nil {
		return
	}
	node.DispatchBubble("onClick", scene.EventContext{
		Raw: "rb-" + ev.Kind,
		Synthetic: &scene.SyntheticEvent{
			Type:          scene.EvClick,
			NativeName:    "onClick",
			Target:        node,
			CurrentTarget: node,
			X:             float64(ev.X),
			Y:             float64(ev.Y),
			Button:        1,
		},
	})
}

// splitterAt 按 class 精确匹配 WebStorm 三区分隔条（gx-splitter-v/h），
// 数据源是 V2 的 DebugAllBoxes 命中框表（与旧 skia hits 同语义）。
func (b *ideBridge) splitterAt(px, py float32) (string, bool) {
	for _, h := range b.win.DebugAllBoxes() {
		cls, _ := h["class"].(string)
		if cls != "gx-splitter-v" && cls != "gx-splitter-h" {
			continue
		}
		x, y := boxF(h, "x"), boxF(h, "y")
		w, hh := boxF(h, "w"), boxF(h, "h")
		if w <= 0 || hh <= 0 {
			continue
		}
		if px >= x && px < x+w && py >= y && py < y+hh {
			if cls == "gx-splitter-v" {
				return "v", true
			}
			return "h", true
		}
	}
	return "", false
}

// findNode 在当前帧场景树里按 NodeID 找节点（与 rustbackend demo 同款）。
func (b *ideBridge) findNode(id string) *scene.Node {
	if id == "" || b.app == nil {
		return nil
	}
	inst := b.app.Instance()
	if inst == nil {
		return nil
	}
	return findNodeIn(inst.Root(), id)
}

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

// ---- 键盘 ----

// ---- 工具 ----

func isLeft(ev rb.InputEvent) bool {
	// V2 pointer 事件的按键在 Event 字段（"left"）；缺省视为左键。
	return ev.Event == "" || ev.Event == "left"
}

func hasMod(ev rb.InputEvent, m string) bool {
	return strings.Contains(ev.Mods, m)
}

// boxF 从 DebugAllBoxes 的 map 里取浮点字段（Rust JSON 过来的数值可能是
// float64/int/json.Number 反序列化产物，统一收敛）。
func boxF(h map[string]any, key string) float32 {
	switch v := h[key].(type) {
	case float64:
		return float32(v)
	case float32:
		return v
	case int:
		return float32(v)
	case int64:
		return float32(v)
	}
	return 0
}

// inputLogf 输入诊断日志（GOX_INPUT_DEBUG=1 启用，写 %TEMP%/gox-ide-input.log）。
// 用于定位「点击定位偏移 / 空格插错位置」类报障：记录每次点击换算与字符输入
// 前后的光标状态，区分「逻辑层错」与「显示层错」。
func inputLogf(format string, args ...any) {
	if os.Getenv("GOX_INPUT_DEBUG") == "" {
		return
	}
	p := filepath.Join(os.TempDir(), "gox-ide-input.log")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	fmt.Fprintf(f, time.Now().Format("15:04:05.000 ")+format+"\n", args...)
	f.Close()
}
