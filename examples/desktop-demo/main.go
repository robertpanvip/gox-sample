// Gox 桌面 Demo —— PULSE 实时数据看板（预制控件版）
// 用 GX 编写，控件外观全部来自 skia 后端预制的 widgets 库，核心运行时零改动。
// 演示：signal 源 + computed 派生 + 预制控件库 + 真实键盘输入 + 事件写 signal + goroutine 数据流。
package main

import (
	Signal "github.com/robertpanvip/gox-core/runtime/signal"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	"github.com/robertpanvip/gox-core/runtime/probe"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

// Brand 品牌标题（业务专属，不进通用控件库）。
func Brand(props scene.Props) *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "column", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "6", Key: "gap"}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#eef3fb", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "30", Key: "font-size"}, scene.Op{Code: scene.OpAttr, Arg: "bold", Key: "weight"}, scene.Op{Code: scene.OpChildText, Arg: "PULSE"}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#6b7a94", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "13", Key: "font-size"}, scene.Op{Code: scene.OpChildText, Arg: "Real-time signal dashboard · widgets"}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 0})
}

// newPulseApp 构造 PULSE 看板的 signal 与 build，供桌面运行与离屏测试共用同一份真实场景树。
// count/name 以返回值暴露，桌面模式的数据流 goroutine 仍可写 signal。
func newPulseApp() (build func() any, count signal.Signal[int], name signal.Signal[string]) {
	count = signal.New(42)
	name = signal.New("operator")
	doubled := signal.Computed(func() int { return count() * 2 })
	loadPct := signal.Computed(func() int { return (count() % 50) * 2 })

	// 紧凑单行规避 GX 编译器跨行缩进边界；signal 写用 () 显式读。
	// 所有按钮/卡片/徽章/进度条/输入框均来自后端预制 widgets 库——JSX 只描述语义。
	build = func() any {
		return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "div"}, scene.Op{Code: scene.OpAttr, Arg: "#0b1020", Key: "bg"}, scene.Op{Code: scene.OpAttr, Arg: "640", Key: "height"}, scene.Op{Code: scene.OpAttr, Arg: "28", Key: "padding"}, scene.Op{Code: scene.OpAttr, Arg: "column", Key: "flex-direction"}, scene.Op{Code: scene.OpAttr, Arg: "18", Key: "gap"}, scene.Op{Code: scene.OpComp, Arg: "widgets.row", Slot: 0}, scene.Op{Code: scene.OpComp, Arg: "widgets.row", Slot: 1}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 2}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 3}, scene.Op{Code: scene.OpComp, Arg: "widgets.row", Slot: 4}, scene.Op{Code: scene.OpClose}}, N: 5}, func() any {
			return widgets.Row(widgets.FlexProps{Gap:Signal.New("12"),Align:Signal.New("center"),Justify:Signal.New("space-between"),Children:func() any {
				return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "Brand", Slot: 0}, scene.Op{Code: scene.OpComp, Arg: "widgets.badge", Slot: 1}, scene.Op{Code: scene.OpClose}}, N: 2}, func() any { return Brand(scene.Props{}) }, func() any {
					return widgets.Badge(widgets.BadgeProps{Label: signal.New("LIVE"), Tone: signal.New("green"), Dot: signal.New(true)})
				})
			},AlignItems:Signal.New(""),Width:Signal.New(""),})
		}, func() any {
			return widgets.Row(widgets.FlexProps{Gap:Signal.New("14"),Children:func() any {
				return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 0}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 1}, scene.Op{Code: scene.OpComp, Arg: "widgets.card", Slot: 2}, scene.Op{Code: scene.OpClose}}, N: 3}, func() any {
					return widgets.Card(widgets.CardProps{Title: signal.New("REQUESTS"), Width: signal.New("196"), Padding: "16", Tone: signal.New("cyan"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpElem, Arg: "b"}, scene.Op{Code: scene.OpAttr, Arg: "#2dd4bf", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "34", Key: "font-size"}, scene.Op{Code: scene.OpAttr, Arg: "bold", Key: "weight"}, scene.Op{Code: scene.OpDynChild, Slot: 0}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 1}, func() any { return fmt.Sprint(count()) })})
				}, func() any {
					return widgets.Card(widgets.CardProps{Title: signal.New("THROUGHPUT"), Width: signal.New("196"), Padding: "16", Tone: signal.New("purple"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpElem, Arg: "b"}, scene.Op{Code: scene.OpAttr, Arg: "#a78bfa", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "34", Key: "font-size"}, scene.Op{Code: scene.OpAttr, Arg: "bold", Key: "weight"}, scene.Op{Code: scene.OpDynChild, Slot: 0}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 1}, func() any { return fmt.Sprint(doubled()) })})
				}, func() any {
					return widgets.Card(widgets.CardProps{Title: signal.New("UPTIME"), Width: signal.New("196"), Padding: "16", Tone: signal.New("orange"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpElem, Arg: "b"}, scene.Op{Code: scene.OpAttr, Arg: "#fb923c", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "34", Key: "font-size"}, scene.Op{Code: scene.OpAttr, Arg: "bold", Key: "weight"}, scene.Op{Code: scene.OpChildText, Arg: "99.98%"}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 0})})
				})
			},Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),Width:Signal.New(""),})
		}, func() any {
			return widgets.Card(widgets.CardProps{Title: signal.New("SYSTEM LOAD"), Width: signal.New("624"), Padding: "16", Tone: signal.New("info"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "widgets.progress", Slot: 0}, scene.Op{Code: scene.OpClose}}, N: 1}, func() any {
				return widgets.Progress(widgets.ProgressProps{Value: signal.Computed(func() int { return loadPct() }), Width: signal.New("560"), Tone: signal.New("cyan"), Label: signal.Computed(func() string { return fmt.Sprint(loadPct()) + "%" })})
			})})
		}, func() any {
			return widgets.Card(widgets.CardProps{Title: signal.New("OPERATOR CONSOLE"), Width: signal.New("624"), Padding: "16", Tone: signal.New("primary"), Children: scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "widgets.input", Slot: 0}, scene.Op{Code: scene.OpElem, Arg: "span"}, scene.Op{Code: scene.OpAttr, Arg: "#8b9bb4", Key: "color"}, scene.Op{Code: scene.OpAttr, Arg: "13", Key: "font-size"}, scene.Op{Code: scene.OpChildText, Arg: "Hello, "}, scene.Op{Code: scene.OpDynChild, Slot: 1}, scene.Op{Code: scene.OpChildText, Arg: " — the text box is backed by a signal (type and press backspace)."}, scene.Op{Code: scene.OpClose}, scene.Op{Code: scene.OpClose}}, N: 2}, func() any {
				return widgets.Input(widgets.InputProps{Id: signal.New("operator"), Value: signal.Computed(func() string { return name() }), Placeholder: signal.New("Type your name…"), Width: signal.New("300"), Tone: signal.New(""), Icon: signal.New(""), OnInput: widgets.BindInput(func(s string) { name(s) })})
			}, func() any { return name() })})
		}, func() any {
			return widgets.Row(widgets.FlexProps{Gap:Signal.New("12"),Children:func() any {
				return scene.Render(scene.Template{Ops: []scene.Op{scene.Op{Code: scene.OpElem, Arg: "#frag"}, scene.Op{Code: scene.OpComp, Arg: "widgets.button", Slot: 0}, scene.Op{Code: scene.OpComp, Arg: "widgets.button", Slot: 1}, scene.Op{Code: scene.OpComp, Arg: "widgets.button", Slot: 2}, scene.Op{Code: scene.OpClose}}, N: 3}, func() any {
					return widgets.Button(widgets.ButtonProps{Label: signal.New("+ BOOST"), Variant: signal.New("primary"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(ctx scene.EventContext) { count(count() + 10) })})
				}, func() any {
					return widgets.Button(widgets.ButtonProps{Label: signal.New("- RESET"), Variant: signal.New("secondary"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(ctx scene.EventContext) { count(count() - 10) })})
				}, func() any {
					return widgets.Button(widgets.ButtonProps{Label: signal.New("CLEAR"), Variant: signal.New("danger"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(ctx scene.EventContext) { name("") })})
				})
			},Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),Width:Signal.New(""),})
		})
	}
	return build, count, name
}

func main() {
	// Offscreen 模式：无显示器下用 Skia CPU 离屏渲染真实场景树，产出截图+
	// 节点树+布局+Render Trace。走完整 app 生命周期，与桌面模式同一份 build。
	offscreen := flag.Bool("offscreen", false, "以 Offscreen 模式运行（无显示器，输出截图与诊断）")
	outDir := flag.String("out", ".", "Offscreen 输出目录")
	flag.Parse()

	build, count, name := newPulseApp()

	// 模拟实时数据流：每 1.4 秒 +1。Offscreen 下不启动，保证截图可重复。
	if !*offscreen {
		go func() {
			for {
				time.Sleep(1400 * time.Millisecond)
				count(count() + 1)
			}
		}()
	}

	// V2 后端装配（阶段 4 切换）：Rust 渲染 + winit 窗口，替代原 GLFW+Skia glwindow。
	// V2 接入层装配：gx.use(Backend) → Use(接口值) + 逐窗 Render；后端按
	// app.Backend 接口形状注入，核心零依赖具体后端。
	handle := app.Use(rb.NewBackend())

	if *offscreen {
		if err := runOffscreen(build, *outDir); err != nil {
			fmt.Fprintln(os.Stderr, "offscreen 失败:", err)
			os.Exit(1)
		}
		return
	}

	app, err := handle.Render(build, app.WindowConfig{Title: "PULSE Dashboard", Width: 760, Height: 640})
	if err != nil {
		panic(err)
	}
	defer handle.Close() // Handle.Close 级联：窗口 Close + 后端 Shutdown

	// rustbackend 专属扩展（BindApp 增量流 / SetDispatcher 输入映射）按能力
	// 经 WindowOf 取回窗口实例后调用——接入层接口保持后端无关。
	win := handle.WindowOf(app).(*rb.Window)

	// 增量动作流接线：Render 后建立基线，之后 signal 更新走 GRX3 delta。
	win.BindApp(app)

	// 输入接线：Rust 侧命中/IME 事件映射到预制 Input 的受控通道（装配层只翻译，
	// 编辑逻辑零条件编译——与 Web 端同一组 widgets 命令）。
	// 连击 tracker 维护 400ms 同点位累计，供 Input 双击选词/三击选行。
	inputHit := rb.NewHitTranslator()

	win.SetDispatcher(func(ev rb.InputEvent) {
		if os.Getenv("GX_EVLOG") != "" {
			fmt.Printf("[ev] kind=%q event=%q text=%q node=%q mods=%q x=%v y=%v\n", ev.Kind, ev.Event, ev.Text, ev.NodeID, ev.Mods, ev.X, ev.Y)
		}

		// Input 指针命中：字级命中（hit_node_id 反查实例 + char_index 精准定位）+ 连击选词/选行。
		// 命中落到哪个输入框由渲染层回传的节点 id 决定，避免多输入框跨框错配。
		if hit, ok := inputHit.ToInputHit(ev); ok {
			if widgets.ApplyInputHit(app.Instance().Root(), hit) {
				return
			}
		}

		// 文本编辑命令统一走 gox-core 的 ApplyTextCommand（与 backend 主 demo 同源）：
		// ime_commit 整串落地（不再逐字符，根治中文丢字）、ime_preedit 带候选区间、
		// backspace/delete 按 grapheme 簇、key_command 覆盖 Ctrl+A/C/V/X/Z/Y。
		// 编辑语义只此一份，单行 Input 与多行 Editor 共用。
		if applyTextCommand(app, func() string { return name() }, ev) {
			return
		}

		// 非文本命令：焦点 / 点击聚焦与 onClick 冒泡。
		// 注：key 字符不在此消费——Rust 已把它归一为 ime_commit/key_command，
		// 重复消费会双重输入（与 Web 端同一组 widgets 命令语义）。
		switch ev.Kind {
		case "focus":
			widgets.Focus(findNode(app, ev.NodeID))
		case "click":
			// 点击接线：后端已做命中测试（NodeID），按 skia-gallery 同一翻译层
			// 模式冒泡派发 onClick（此前缺失导致按钮 onClick 全部失灵）。
			if n := findNode(app, ev.NodeID); n != nil {
				// 点击聚焦语义（同浏览器）：点输入框聚焦，点其他区域失焦。
				widgets.Focus(n)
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
	})

	handle.Run() // Host 唯一主循环（P4 目标态）：app.Run 退化为 no-op，必须走 Handle.Run
}

// findNode 在当前帧场景树里按 NodeID 找节点（焦点事件定位用）。
func findNode(app *app.App, id string) *scene.Node {
	return findNodeIn(app.Instance().Root(), id)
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

// focusedInput 从当前帧取回聚焦的输入框节点。
func focusedInput(app *app.App) *scene.Node {
	return widgets.FocusedInputIn(app.Instance().Root())
}

// applyTextCommand 把 Rust 事件翻译成中文命令，交给 gox-core 通用适配器执行。
// 装配层只做三件事：事件→命令转换、构造 target、注入平台能力（剪贴板/Escape）。
// 编辑语义只在 widgets.ApplyTextCommand 一处，避免逐字符丢字/双重触发/Escape 关窗。
func applyTextCommand(app *app.App, value func() string, ev rb.InputEvent) bool {
	cmd, ok := rb.ToTextCommand(ev)
	if !ok {
		return false
	}
	target := &widgets.InputTarget{Node: focusedInput(app), Value: value}
	env := widgets.TextCommandEnv{
		ClipboardGet: rb.ClipboardGet,
		ClipboardSet: func(s string) { rb.ClipboardSet(s) },
		Escape:       func() { /* 取消组字/选区由 ApplyTextCommand 内部完成 */ },
	}
	return widgets.ApplyTextCommand(target, cmd, env)
}

// runOffscreen 用 Skia CPU 离屏渲染真实 PULSE 场景树，输出截图与结构化诊断。
// 关键点：复用本文件同一个 build 闭包——不是另写的测试组件；经 probe.AppDriver
// 的 LoadApp 走 app.OpenWith + app.Render 完整生命周期（组件副作用/响应式接线
// 全部发生），再由同一套 Skia 光栅绘制，最后 readback 像素。
func runOffscreen(build func() any, outDir string) error {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}
	bp := &probe.AppBlueprint{
		Name: "desktop-demo", Title: "PULSE Dashboard",
		Width: 760, Height: 640, Kind: "gx", Build: build,
	}
	// 固定时钟 + DPR，保证跨次截图可重复。全量单轨到 GPU 离屏（llvmpipe 软件模拟）。
	cfg := probe.OffscreenConfig{
		Mode:  probe.RenderModeGPUOffscreen,
		Width: 760, Height: 640,
		App:         "desktop-demo",
		Determinism: probe.DeterminismConfig{FixedClockUnixNano: 1700000000000000000, DPR: 1},
	}
	driver := probe.AppDriver(rb.NewGPUProbeDriver())
	defer driver.Close()
	if err := driver.LoadApp(bp, cfg); err != nil {
		return err
	}
	pngPath := filepath.Join(outDir, "pulse-offscreen.png")
	snap, err := driver.Snapshot(probe.SnapshotOpts{
		Screenshot: true, PNGPath: pngPath, WithTree: true,
	})
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "pulse-offscreen.json"), append(data, '\n'), 0644); err != nil {
		return err
	}
	fmt.Printf("offscreen ok: backend=%s mode=%s frames=%d nodes=%d png=%s sha=%s\n",
		snap.Backend, snap.Mode, snap.Frames, len(probe.FlattenTree(snap.Tree)), snap.PNGPath, snap.PNGSha256)
	return nil
}
