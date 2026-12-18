package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	"github.com/robertpanvip/gox-core/runtime/probe"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/widgets"
)

func main() {
	offscreen := flag.Bool("offscreen", false, "离屏渲染模式")
	outDir := flag.String("out", ".", "离屏输出目录")
	record := flag.Bool("record", false, "录制模式：逐帧注入状态出 PNG")
	frames := flag.Int("frames", 0, "录制帧数")
	smooth := flag.Bool("smooth", false, "流畅录制模式：连续插值拖拽动画")
	flag.Parse()

	initStore()

	if *record {
		fn := runRecord
		if *smooth {
			fn = runRecordSmooth
		}
		if err := fn(*outDir, *frames); err != nil {
			fmt.Fprintln(os.Stderr, "record 失败:", err)
			os.Exit(1)
		}
		return
	}

	handle := app.Use(rb.NewBackend())
	if *offscreen {
		if err := runOffscreen(*outDir); err != nil {
			fmt.Fprintln(os.Stderr, "offscreen 失败:", err)
			os.Exit(1)
		}
		return
	}

	a, err := handle.Render(func() any { return build() }, app.WindowConfig{Title: "GoX Kanban", Width: 1280, Height: 800})
	if err != nil {
		panic(err)
	}
	defer handle.Close()

	win := handle.WindowOf(a).(*rb.Window)
	win.BindApp(a)
	win.SetDispatcher(func(ev rb.InputEvent) {
		switch ev.Kind {
		case "ime_commit":
			widgets.ClearPreedit()
			for _, ch := range ev.Text {
				widgets.InputChar(focusedInput(a), ch)
			}
		case "ime_preedit":
			widgets.InputPreedit(focusedInput(a), ev.Text)
		case "focus":
			widgets.Focus(findNode(a.Instance().Root(), ev.NodeID))
		case "backspace":
			widgets.InputBackspace(focusedInput(a))
		case "click":
			if n := findNode(a.Instance().Root(), ev.NodeID); n != nil {
				widgets.Focus(n)
				n.DispatchBubble("onClick", scene.EventContext{
					Raw: "rust-pointer",
					Synthetic: &scene.SyntheticEvent{
						Type: scene.EvClick, NativeName: "onClick",
						Target: n, CurrentTarget: n,
						X: float64(ev.X), Y: float64(ev.Y),
					},
				})
			}
		case "drag":
			// 原生拖拽事件族（onDragStart/onDragOver/onDrop/onDragEnd）：
			// EventContext 会把 backend 透传的 dataTransfer 写入 SyntheticEvent，
			// 业务 handler 用 e.Synthetic.DataTransfer() 读回同一载荷。
			if n := findNode(a.Instance().Root(), ev.NodeID); n != nil {
				name := ev.Event
				if name == "" {
					name = "onDrag"
				}
				n.DispatchBubble(name, ev.EventContext(n))
			}
		}
	})
	handle.Run()
}

func focusedInput(a *app.App) *scene.Node { return widgets.FocusedInputIn(a.Instance().Root()) }

func findNode(n *scene.Node, id string) *scene.Node {
	if n == nil {
		return nil
	}
	if n.ID.String() == id {
		return n
	}
	for _, c := range n.Children {
		if hit := findNode(c, id); hit != nil {
			return hit
		}
	}
	return nil
}

func runOffscreen(outDir string) error {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	bp := &probe.AppBlueprint{Name: "gox-kanban", Title: "GoX Kanban", Width: 1280, Height: 800, Kind: "gx", Build: func() any { return build() }}
	cfg := probe.OffscreenConfig{Mode: probe.RenderModeGPUOffscreen, Width: 1280, Height: 800, App: "gox-kanban", Determinism: probe.DeterminismConfig{FixedClockUnixNano: 1700000000000000000, DPR: 1}}
	driver := probe.AppDriver(rb.NewGPUProbeDriver())
	defer driver.Close()
	if err := driver.LoadApp(bp, cfg); err != nil {
		return err
	}
	pngPath := filepath.Join(outDir, "kanban-offscreen.png")
	snap, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true})
	if err != nil {
		return err
	}
	data, _ := json.MarshalIndent(snap, "", "  ")
	_ = os.WriteFile(filepath.Join(outDir, "kanban-offscreen.json"), append(data, '\n'), 0644)
	fmt.Printf("offscreen ok: backend=%s mode=%s frames=%d nodes=%d png=%s\n", snap.Backend, snap.Mode, snap.Frames, len(probe.FlattenTree(snap.Tree)), snap.PNGPath)
	return nil
}

// runRecord：逐帧注入看板状态，用离屏 GPU 真渲染出 PNG 序列，供 ffmpeg 合成视频。
func runRecord(outDir string, frames int) error {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	bp := &probe.AppBlueprint{Name: "gox-kanban", Title: "GoX Kanban", Width: 1280, Height: 800, Kind: "gx", Build: func() any { return build() }}
	cfg := probe.OffscreenConfig{Mode: probe.RenderModeGPUOffscreen, Width: 1280, Height: 800, App: "gox-kanban", Determinism: probe.DeterminismConfig{FixedClockUnixNano: 1700000000000000000, DPR: 1}}
	driver := probe.AppDriver(rb.NewGPUProbeDriver())
	defer driver.Close()
	if err := driver.LoadApp(bp, cfg); err != nil {
		return err
	}

	shots := []func(){}
	// 帧脚本：展示看板应用的核心交互（真实调用数据层，画面随之变化）
	// 0:初始 1:搜索编译器 2:清空 3:生活清单 4:切回 5:新建卡片
	// 6:删除卡片 7:浅色主题 8:深色主题
	shots = append(shots,
		func() { setSearch(""); selectBoard("b-work"); setTheme("dark") },
		func() { setSearch("编译器") },
		func() { setSearch("") },
		func() { selectBoard("b-life") },
		func() { selectBoard("b-work") },
		func() { addCard("c-todo", "录屏演示：新任务") },
		func() { removeCard("c-todo", "k3") },
		func() { setTheme("light") },
		func() { setTheme("dark") },
	)

	// 每个场景：重置到干净种子数据 → 施加该场景动作 → 重新 LoadApp 构建全新场景树。
	// 离屏 probe 的 Snapshot 不会因 signal 变化重算 For 列表，所以列表结构变化
	// （增删卡片/切板）必须靠重建场景树来呈现。
	_ = shots // shots 仅用于占用原逻辑；真实场景在下方按状态重建。
	type sceneStep struct {
		label string
		apply func()
	}
	steps := []sceneStep{
		{"初始 产品研发", func() {}},
		{"搜索 编译器", func() { setSearch("编译器") }},
		{"清空搜索", func() {}},
		{"生活清单", func() { selectBoard("b-life") }},
		{"切回 产品研发", func() {}},
		{"新建卡片", func() { addCard("c-todo", "录屏演示：新任务") }},
		{"删除卡片", func() { removeCard("c-todo", "k3") }},
		// 原生拖拽：dragBegin 写入 backend dataTransfer → 高亮目标列 → 从 backend
		// 读回 payload → handleDrop 落位。真正经 backend 往返。
		{"拖拽：抓起卡片并高亮待验收", func() {
			dragBeginCard(scene.EventContext{}, "c-todo", "k1", "设计登录页视觉稿", "#a855f7")
			store.DragOverCol("c-review")
			moveDragPreview(520, 300)
		}},
		{"拖拽落位：k1 移入待验收", func() {
			dragBeginCard(scene.EventContext{}, "c-todo", "k1", "设计登录页视觉稿", "#a855f7")
			dragDropFromBackend("c-review")
		}},
		{"修改标题：看板改名", func() { doCycleRenameBoard("b-work", "产品研发") }},
		{"修改标题：列改名", func() { doCycleRenameColumn("c-todo", "待办") }},
		{"浅色主题", func() { setTheme("light") }},
		{"深色主题", func() {}},
	}
	repeat := 6
	f := 0
	for si, st := range steps {
		// 每个场景重建 store：干净种子 + 该场景状态
		bs := seedBoards()
		store.Boards(bs)
		store.ActiveID(bs[0].ID)
		store.Search("")
		store.Theme("dark")
		store.DragOverCol("")
		store.DraggingCard("")
		rb.SetDragPayload("")
		st.apply()

		if err := driver.LoadApp(bp, cfg); err != nil {
			return err
		}
		for r := 0; r < repeat; r++ {
			path := filepath.Join(outDir, fmt.Sprintf("frame_%04d.png", f))
			_, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: path})
			if err != nil {
				return err
			}
			fmt.Printf("frame %04d scene=%d %s\n", f, si, st.label)
			f++
			if frames > 0 && f >= frames {
				return nil
			}
		}
	}
	return nil
}

// runRecordSmooth：流畅演示录制。
// 旧版 runRecord 的一个场景只 LoadApp 一次、连拍 6 张相同帧，12fps 播放时
// 就是「每 0.5 秒跳一格」的幻灯片。离屏 probe 的动态属性（left/top/bg 等）
// 是在 LoadApp 构建场景树时求值的，所以这里改为「每帧先推进动画状态，再
// LoadApp 重建场景树，再截一帧」，并用 30fps + 缓动插值生成连续中间帧。
func runRecordSmooth(outDir string, frames int) error {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	bp := &probe.AppBlueprint{Name: "gox-kanban", Title: "GoX Kanban", Width: 1280, Height: 800, Kind: "gx", Build: func() any { return build() }}
	cfg := probe.OffscreenConfig{Mode: probe.RenderModeGPUOffscreen, Width: 1280, Height: 800, App: "gox-kanban", Determinism: probe.DeterminismConfig{FixedClockUnixNano: 1700000000000000000, DPR: 1}}
	driver := probe.AppDriver(rb.NewGPUProbeDriver())
	defer driver.Close()

	// 干净种子状态，主题固定深色。
	bs := seedBoards()
	store.Boards(bs)
	store.ActiveID(bs[0].ID)
	store.Search("")
	store.Theme("dark")
	store.DragOverCol("")
	store.DraggingCard("")
	rb.SetDragPayload("")

	type step struct {
		label string
		apply func()
	}
	var steps []step

	// 开场静止：让观众看清完整看板。
	for i := 0; i < 12; i++ {
		steps = append(steps, step{"开场", func() {}})
	}

	// 抓起 k1：整卡从原位移出，后面卡片流动填补；飞卡出现在鼠标处。
	startX, startY := 360.0, 196.0
	endX, endY := 868.0, 300.0
	steps = append(steps, step{"抓起卡片", func() {
		rb.SetDragPayload(dragPayloadCard("c-todo", "k1"))
		beginCardDrag("c-todo", "k1", startX, startY)
	}})

	// 拖拽移动：缓动插值 + 抛物线弧度，鼠标途经的列依次高亮。
	ease := func(t float64) float64 {
		if t < 0.5 {
			return 4 * t * t * t
		}
		return 1 - math.Pow(-2*t+2, 3)/2
	}
	colAtX := func(x float64) string {
		switch {
		case x < 486:
			return "c-todo"
		case x < 740:
			return "c-doing"
		case x < 994:
			return "c-review"
		default:
			return "c-done"
		}
	}
	const moveFrames = 48
	for i := 1; i <= moveFrames; i++ {
		t := float64(i) / float64(moveFrames)
		e := ease(t)
		x := startX + (endX-startX)*e
		y := startY + (endY-startY)*e - 46*math.Sin(math.Pi*t)
		xx, yy, col := x, y, colAtX(x)
		steps = append(steps, step{"拖拽移动", func() {
			moveDragPreview(xx, yy)
			store.DragOverCol(col)
		}})
	}

	// 悬停目标列：飞卡停在待验收列上方，列高亮。
	for i := 0; i < 8; i++ {
		steps = append(steps, step{"悬停目标列", func() {}})
	}

	// 落位：卡片进入待验收列，飞卡消失，列恢复。
	steps = append(steps, step{"落位", func() {
		dragDropFromBackend("c-review")
	}})

	// 结果展示：静止展示卡片已在目标列。
	for i := 0; i < 16; i++ {
		steps = append(steps, step{"结果", func() {}})
	}

	f := 0
	for _, st := range steps {
		st.apply()
		if err := driver.LoadApp(bp, cfg); err != nil {
			return err
		}
		path := filepath.Join(outDir, fmt.Sprintf("frame_%04d.png", f))
		if _, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: path}); err != nil {
			return err
		}
		fmt.Printf("frame %04d %s\n", f, st.label)
		f++
		if frames > 0 && f >= frames {
			return nil
		}
	}
	return nil
}

var _ = strings.ToLower
