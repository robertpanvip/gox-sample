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
	"sort"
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
}

// applyTextCommand 把 Rust 事件翻译成中立命令，交给 gox-core 通用适配器执行。
// 编辑语义（中文整串落地/组字/退格/快捷键/剪贴板/撤销重做）只此一份，
// 与 demo 单行 Input、playground 多行 Editor 共用；本层只构造 target + 注入平台能力。
func (b *ideBridge) applyTextCommand(ev rb.InputEvent) bool {
	cmd, ok := rb.ToTextCommand(ev)
	if !ok {
		return false
	}
	env := widgets.TextCommandEnv{
		ClipboardGet: rb.ClipboardGet,
		ClipboardSet: func(s string) { rb.ClipboardSet(s) },
		Escape:       func() { ui.Ed().ClearPreedit(); ui.Ed().ClearSelection() },
	}
	return widgets.ApplyTextCommand(ui.Ed(), cmd, env)
}

// dispatch 实现 rb.Window.SetDispatcher 的回调签名，在 Host 事件泵内同步调用。
func (b *ideBridge) dispatch(ev rb.InputEvent) {
	// 文本编辑命令优先交给通用适配器；命中/滚动/光标移动等非文本事件走下方分派。
	// 注意：不能在此提前 return——下方还有 FlushInteractive 与 DEV 热更新要执行。
	if !b.applyTextCommand(ev) {
		switch ev.Kind {
		case "pointer_down":
			b.onPointerDown(ev)
		case "pointer_move":
			b.onPointerMove(ev)
		case "pointer_up":
			b.onPointerUp(ev)
		case "click":
			b.onClick(ev)
		case "wheel":
			// winit 约定 y 正=向上滚（Rust 侧原样透传），取负转"向下为正行数"。
			ui.EditorScrollLines(-float64(ev.Y) * 3)
		case "key":
			b.onKey(ev)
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

func (b *ideBridge) onPointerDown(ev rb.InputEvent) {
	if !isLeft(ev) {
		return
	}
	px, py := ev.X, ev.Y
	inputLogf("pointer_down px=%.1f py=%.1f node=%s", px, py, ev.NodeID)

	// 分隔条拖拽优先于编辑器选区（与旧装配层顺序一致）。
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
		return
	}

	// 编辑器：定点 / Shift 扩展 / 双击选词 / 三击选行 / 拖拽起点。
	if line, col, ok := b.editorHit(px, py); ok {
		shift := hasMod(ev, "shift")
		now := time.Now()
		if !shift && now.Sub(b.clickTime) < 400*time.Millisecond &&
			math.Abs(float64(px-b.clickX)) < 6 && math.Abs(float64(py-b.clickY)) < 6 {
			b.clickCount++
		} else {
			b.clickCount = 1
		}
		b.clickTime, b.clickX, b.clickY = now, px, py
		switch {
		case shift:
			ui.EditorExtendTo(line, col)
		case b.clickCount == 2:
			ui.EditorSelectWord(line, col)
		case b.clickCount >= 3:
			ui.EditorSelectLine(line)
			b.clickCount = 1 // 四击不再重复选行
		default:
			ui.EditorSetSelect(line, col)
			b.dragging = true
		}
	}
}

func (b *ideBridge) onPointerMove(ev rb.InputEvent) {
	if b.splitDrag {
		if b.splitAxis == "v" {
			ui.SetLayoutProjectW(b.splitStartW + int(ev.X-b.splitStartX))
		} else {
			// 终端在下方：向上拖(y 减小)增大高度，故取负号。
			ui.SetLayoutTerminalH(b.splitStartH - int(ev.Y-b.splitStartY))
		}
		// 布局尺寸写在动态子树内部，增量帧不刷新，走完整重绘。
		if b.rerender != nil {
			b.rerender()
		}
		return
	}
	if !b.dragging {
		return
	}
	if line, col, ok := b.editorHit(ev.X, ev.Y); ok {
		ui.EditorExtendTo(line, col)
	}
}

func (b *ideBridge) onPointerUp(ev rb.InputEvent) {
	b.dragging = false
	if b.splitDrag {
		b.splitDrag = false
		ui.SetSplitDragging(false)
		if b.rerender != nil {
			b.rerender()
		}
	}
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

// editorHit 把屏幕点换算成编辑器 (行, 列)：行取 .gx-editor-row 命中框
// （可见行按 y 排序后序号即文档行号），列换算交给 ui.PickColumn（与 caret
// 渲染同一套字符度量）。行内前 50 逻辑点是行号槽(42)+间距(8)，点击行号区
// 等价列 0（PickColumn 对负数返回 0）。
func (b *ideBridge) editorHit(px, py float32) (int, int, bool) {
	type rowBox struct{ x, y float32 }
	var rows []rowBox
	for _, h := range b.win.DebugAllBoxes() {
		cls, _ := h["class"].(string)
		if !strings.Contains(cls, "gx-editor-row") {
			continue
		}
		hh := boxF(h, "h")
		if hh <= 0 {
			continue
		}
		rows = append(rows, rowBox{boxF(h, "x"), boxF(h, "y")})
	}
	if len(rows) == 0 {
		return 0, 0, false
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].y < rows[j].y })
	for idx, r := range rows {
		if py >= r.y && py < r.y+22 {
			relX := float64(px) - (float64(r.x) + 50)
			col := ui.PickColumn(idx, relX)
			inputLogf("editorHit px=%.1f py=%.1f r.x=%.1f idx=%d relX=%.1f col=%d",
				px, py, r.x, idx, relX, col)
			return idx, col, true
		}
	}
	return 0, 0, false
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

// onKey 快捷键与导航键翻译，映射表与旧 GLFW 装配层逐条对齐。
func (b *ideBridge) onKey(ev rb.InputEvent) {
	if ev.Event != "down" && ev.Event != "repeat" {
		return
	}
	ctrl := hasMod(ev, "ctrl")
	shift := hasMod(ev, "shift")
	key := strings.ToLower(ev.Text)
	inputLogf("key text=%q mods=%q ctrl=%v", ev.Text, ev.Mods, ctrl)

	// winit 0.30 的 Named 方向键是 ArrowRight/ArrowLeft/ArrowUp/ArrowDown，
	// 而翻译层（与旧 GLFW 装配层对齐）用 Right/Left/Up/Down。归一后再匹配，
	// 否则方向键事件到达但 switch 落空——光标完全不动。
	switch ev.Text {
	case "ArrowRight":
		key = "right"
	case "ArrowLeft":
		key = "left"
	case "ArrowUp":
		key = "up"
	case "ArrowDown":
		key = "down"
	}

	// 文本编辑命令（Ctrl+A/C/X/V/Z/Y、Backspace、Delete、Escape）已由 Rust 归一为
	// key_command 并在 applyTextCommand 里统一处理；Ctrl+Enter(运行)、Tab、方向键、
	// Home/End、Enter(换行) 仍走原始 key，属于应用/几何命令，在此保留。
	if ctrl && key == "enter" {
		ui.TriggerRun()
		return
	}

	switch key {
	case "up":
		ui.EditorMoveEx(-1, 0, shift)
	case "down":
		ui.EditorMoveEx(1, 0, shift)
	case "left":
		if ctrl {
			ui.EditorMoveWord(-1, shift)
		} else {
			ui.EditorMoveEx(0, -1, shift)
		}
	case "right":
		if ctrl {
			ui.EditorMoveWord(1, shift)
		} else {
			ui.EditorMoveEx(0, 1, shift)
		}
	case "home":
		ui.EditorKeyHome(shift)
	case "end":
		ui.EditorKeyEnd(shift)
	case "enter":
		ui.EditorNewline()
	case "tab":
		ui.EditorInsert("\t")
	}
}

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
