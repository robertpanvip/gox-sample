// 高级样式验证 demo（V2 rustbackend）：position:absolute / box-shadow / overflow 虚拟滚动 / transition。
// 首帧截图验证 absolute/shadow/虚拟滚动；1 秒后定时器触发 transition，验证动画插值。
// GX_AUTOCLOSE_MS=N 支持脚本化截图验收。
package main

import (
	Signal "github.com/robertpanvip/gox-core/runtime/signal"
	"fmt"
	"os"
	"strings"
	"time"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

func label(value, color, size string) *scene.Instance {
	return scene.Render(scene.Template{Ops: []scene.Op{
		{Code: scene.OpElem, Arg: "span"},
		{Code: scene.OpAttr, Key: "color", Arg: color},
		{Code: scene.OpAttr, Key: "font-size", Arg: size},
		{Code: scene.OpChildText, Arg: value},
		{Code: scene.OpClose},
	}})
}

// 包级 signal：buildTree 与定时器 goroutine 共享（原 main 局部变量上提）。
var (
	scrollTop = signal.New(0.0)
	barWidth  = signal.New(60.0) // transition 目标宽度
	barColor  = signal.New("#4ade80")
	fruit     = signal.New("苹果 Apple") // Select 当前选中值
)

func main() {
	cfg := app.WindowConfig{
		Title: "Skia Advanced Styles", Width: 900, Height: 1600,
	}
	// GX_NODECOR=1 时验证无边框 + 透明窗口配置（不设 bg 的场景区可透出桌面）。
	if os.Getenv("GX_NODECOR") == "1" {
		cfg.Decorated = app.NoDecorations()
		cfg.Transparent = true
	}
	// 鼠标穿透（GX_PASSTHROUGH=1 区域级 / GX_PASSTHROUGH=whole 整窗级）：
	// V2 MousePassthrough 已接线。区域级恢复旧 glwindow 语义——透明区点击落到
	// 后面窗口、内容区可点，输入形状随帧自动更新（内容矩形变更才调 XShape）；
	// 整窗级为全窗穿透。区域级目前仅 X11 支持（Win/macOS 需回退整窗级）。
	passthrough := strings.ToLower(os.Getenv("GX_PASSTHROUGH"))
	handle := app.Use(rb.NewBackend()) // V2 接入层：gx.use(Backend) 接口值注入
	app, err := handle.Render(func() any {
		return buildTree()
	}, cfg)
	if err != nil {
		panic(err)
	}
	defer handle.Close() // Handle.Close 级联：窗口 Close + 后端 Shutdown

	win := handle.WindowOf(app).(*rb.Window)
	switch passthrough {
	case "1", "region", "true":
		if err := win.SetMousePassthroughMode(rb.PassthroughRegion); err != nil {
			panic(err)
		}
	case "whole":
		if err := win.SetMousePassthroughMode(rb.PassthroughWhole); err != nil {
			panic(err)
		}
	}
	win.BindApp(app) // GRX3 增量流
	win.BindApp(app) // GRX3 增量流
	win.SetDispatcher(func(ev rb.InputEvent) {
		switch ev.Kind {
		case "ime_commit":
			widgets.ClearPreedit() // 上屏前清掉未上屏的组字预览
			for _, ch := range ev.Text {
				widgets.InputChar(focusedInput(app), ch)
			}
		case "ime_preedit":
			// 组字态：未上屏的临时串交给预制 Input 显示层（不进 value/onInput）。
			widgets.InputPreedit(focusedInput(app), ev.Text)
		case "focus":
			widgets.Focus(findNode(app, ev.NodeID))
		case "backspace":
			widgets.InputBackspace(focusedInput(app))
		}
	})

	// 定时器：滚动列表 + 触发 transition（动画由帧循环持续推进）。
	go func() {
		time.Sleep(1200 * time.Millisecond)
		barWidth(520)
		barColor("#38bdf8")
		for i := 1; i <= 12; i++ {
			time.Sleep(120 * time.Millisecond)
			scrollTop(float64(i * 40))
		}
	}()

	// 脚本化验收：GX_AUTOCLOSE_MS=N 毫秒后自动关窗退出（截图/CI 冒烟）。
	if v := os.Getenv("GX_AUTOCLOSE_MS"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			go func() {
				time.Sleep(time.Duration(n) * time.Millisecond)
				win.RequestClose()
			}()
		}
	}

	handle.Run() // Host 唯一主循环（P4 目标态）
}

// buildTree 构造全部样式验证场景（原 main 内 Render 闭包抽出）。
func buildTree() any {
	return widgets.Col(widgets.FlexProps{Width:Signal.New("900"),Height:"1600",Padding:"20",Gap:Signal.New("14"),Bg:"#0b1020",Children:func() any {
			return []any{
				label("高级样式验证 · Skia", "#7dd3fc", "20"),

				// 1) absolute：相对卡片（position:relative）右上角的徽标。
				scene.Render(scene.Template{Ops: []scene.Op{
					{Code: scene.OpElem, Arg: "div"},
					{Code: scene.OpAttr, Key: "width", Arg: "580"}, {Code: scene.OpAttr, Key: "height", Arg: "56"},
					{Code: scene.OpAttr, Key: "bg", Arg: "#161d2e"}, {Code: scene.OpAttr, Key: "border-radius", Arg: "8"},
					// 徽标：absolute 相对本卡片定位（卡片是最近 positioned 祖先）
					{Code: scene.OpElem, Arg: "div"},
					{Code: scene.OpAttr, Key: "position", Arg: "absolute"},
					{Code: scene.OpAttr, Key: "top", Arg: "8"}, {Code: scene.OpAttr, Key: "right", Arg: "12"},
					{Code: scene.OpAttr, Key: "width", Arg: "56"}, {Code: scene.OpAttr, Key: "height", Arg: "24"},
					{Code: scene.OpAttr, Key: "bg", Arg: "#f43f5e"}, {Code: scene.OpAttr, Key: "border-radius", Arg: "12"},
					{Code: scene.OpChildText, Arg: "NEW"}, {Code: scene.OpClose},
					{Code: scene.OpClose},
				}}),

				// 2) box-shadow：带阴影的卡片。
				box(widgets.Col(widgets.FlexProps{Width:Signal.New("560"),Height:40,Bg:"#1e293b",BorderRadius:10,BoxShadow:"0 6px 16px 2px rgba(0,0,0,0.55)",Padding:12,Children:func() any { return []any{label("box-shadow · 柔和阴影卡片", "#f8fafc", "15")} },Gap:Signal.New(""),Align:Signal.New(""),Justify:Signal.New(""),}), nil),

				// 3) transition：宽度与颜色在 600ms 内缓动。
				widgets.Col(widgets.FlexProps{Width:Signal.New("560"),Gap:Signal.New("6"),Children:func() any {
						return []any{
							label("transition · 宽度/颜色 600ms ease-in-out", "#e2e8f0", "14"),
							scene.Render(scene.Template{Ops: []scene.Op{
								{Code: scene.OpElem, Arg: "div"},
								{Code: scene.OpAttr, Key: "height", Arg: "18"},
								{Code: scene.OpAttr, Key: "border-radius", Arg: "9"},
								{Code: scene.OpAttr, Key: "transition", Arg: "width 600ms ease-in-out, bg 600ms ease-in-out"},
								{Code: scene.OpDynAttr, Key: "width", Slot: 0},
								{Code: scene.OpDynAttr, Key: "bg", Slot: 1},
								{Code: scene.OpClose},
							}, N: 2},
								func() any { return fmt.Sprintf("%g", barWidth()) },
								func() any { return barColor() },
							),
						}
					},Align:Signal.New(""),Justify:Signal.New(""),}),

				// 4) overflow + VirtualList：1000 项只渲染可见窗口。
				label("VirtualList · 1000 项 / 仅渲染可见窗口", "#fbbf24", "14"),
				widgets.VirtualList(widgets.VirtualListProps{Count:1000,ItemHeight:34,ViewportHeight:170,Overscan:2,Width:560,Bg:"#111827",ScrollTop:func() any { return scrollTop() },RenderItem:func(i int) *scene.Instance {
						bg := "#1e293b"
						if i%2 == 0 {
							bg = "#172033"
						}
						return widgets.Col(widgets.FlexProps{Width:Signal.New("560"),Height:34,Bg:bg,Padding:8,Children:func() any {
								return []any{label(fmt.Sprintf("  item #%03d", i), "#cbd5e1", "14")}
							},Gap:Signal.New(""),Align:Signal.New(""),Justify:Signal.New(""),})
					},}),

				// ===== 企业级组件（Tooltip/Form/TimePicker/Table/FilePicker） =====
				label("企业级组件 · Tooltip / Form / TimePicker / Table / FilePicker", "#c084fc", "18"),

				// 5) Tooltip：state 初始打开，首帧即展示气泡（hover 触发在其它场景）。
				widgets.Tooltip(widgets.TooltipProps{State:widgets.NewPopoverState(true),Placement:Signal.New("bottom"),Trigger:func() any { return label("  ⓘ 悬停我 ", "#e2e8f0", "14") },Content:func() any { return label("  这是一条提示气泡 Tooltip  ", "#f8fafc", "13") },Width:Signal.New("200"),Open:Signal.New(false),Offset:Signal.New(""),}),

				// 6) Form + FormItem：标题/必填/字段错误/提交按钮。
				widgets.Form(widgets.FormProps{Title:Signal.New("账户设置"),Width:Signal.New("560"),OnSubmit:widgets.BindSubmit(func() {}),Children:func() any {
						return widgets.Col(widgets.FlexProps{Width:Signal.New("540"),Gap:Signal.New("8"),Children:func() any {
								return []any{
									widgets.FormItem(widgets.FormItemProps{Label:Signal.New("邮箱"),Name:Signal.New("email"),Required:true,Hint:Signal.New("我们不会公开你的邮箱"),Error:func() any { return "邮箱格式不正确" },Children:func() any {
											return widgets.Input(widgets.InputProps{Id: signal.New(""), Value: signal.Computed(func() string { return "demo@gox.dev" }), Placeholder: signal.New(""), Width: signal.New("260"), Tone: signal.New(""), Icon: signal.New(""), OnInput: nil})
										},Width:Signal.New(""),}),
									widgets.FormItem(widgets.FormItemProps{Label:Signal.New("昵称"),Name:Signal.New("nick"),Children:func() any {
											return widgets.Input(widgets.InputProps{Id: signal.New(""), Value: signal.Computed(func() string { return "Gox 用户" }), Placeholder: signal.New(""), Width: signal.New("260"), Tone: signal.New(""), Icon: signal.New(""), OnInput: nil})
										},Hint:Signal.New(""),Width:Signal.New(""),}),
								}
							},Align:Signal.New(""),Justify:Signal.New(""),})
					},Gap:Signal.New(""),SubmitLabel:Signal.New(""),}),

				// 7) TimePicker：带秒的 24 小时制。
				widgets.Row(widgets.FlexProps{Width:Signal.New("560"),Gap:Signal.New("10"),AlignItems:Signal.New("center"),Children:func() any {
						return []any{
							label("TimePicker:", "#94a3b8", "14"),
							widgets.TimePicker(widgets.TimePickerProps{Value:func() any { return "09:30:15" },WithSeconds:true,Width:Signal.New("110"),Tone:Signal.New(""),Placeholder:Signal.New(""),}),
						}
					},Align:Signal.New(""),Justify:Signal.New(""),}),

				// 7b) Select：下拉选择，signal 驱动当前值 + 回写。
				widgets.Row(widgets.FlexProps{Width:Signal.New("560"),Gap:Signal.New("10"),AlignItems:Signal.New("center"),Children:func() any {
						return []any{
							label("Select:", "#94a3b8", "14"),
							widgets.Select(widgets.SelectProps{Value:Signal.Computed(func() string { return fruit() }),Options:[]string{"苹果 Apple", "香蕉 Banana", "橙子 Orange", "葡萄 Grape"},Placeholder:Signal.New("选择一种水果"),Width:Signal.New("200"),OnChange:widgets.BindValue(func(v string) { fruit(v) }),MenuWidth:Signal.New(""),Tone:Signal.New(""),Placement:Signal.New(""),Disabled:Signal.New(false),}),
						}
					},Align:Signal.New(""),Justify:Signal.New(""),}),

				// 8) Table：3 列 8 行，斑马纹 + 可排序列头。
				widgets.Table(widgets.TableProps{Columns:[]widgets.TableColumn{
						{Key: "name", Title: "姓名", Width: "120", Sortable: true},
						{Key: "role", Title: "角色", Width: "120"},
						{Key: "city", Title: "城市", Width: "120"},
					},Rows:func() any {
						names := []string{"张三", "李四", "王五", "赵六", "钱七", "孙八", "周九", "吴十"}
						rows := make([]any, len(names))
						for i, n := range names {
							rows[i] = []string{n, "工程师", []string{"北京", "上海", "深圳", "杭州"}[i%4]}
						}
						return rows
					},ScrollTop:func() float64 { return 0 },RowHeight:30,ViewportHeight:250,Width:Signal.New("560"),}),

				// 9) FilePicker：点击才弹原生对话框，截图不会触发，安全展示。
				widgets.FilePicker(widgets.FilePickerProps{Label:Signal.New("选择文件…"),Width:Signal.New("200"),OnPick:widgets.BindPick(func([]string) {}),Tone:Signal.New(""),}),

				// ===== Context / Theme：运行时主题切换 =====
				label("Context / Theme · 运行时切换主题", "#f472b6", "18"),
				widgets.Row(widgets.FlexProps{Width:Signal.New("560"),Gap:Signal.New("10"),AlignItems:Signal.New("center"),Children:func() any {
						return []any{
							widgets.Button(widgets.ButtonProps{Label: signal.New("深色"), Variant: signal.New("secondary"), Width: signal.New("80"), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(scene.EventContext) { widgets.SetTheme(widgets.DarkTheme) })}),
							widgets.Button(widgets.ButtonProps{Label: signal.New("浅色"), Variant: signal.New("secondary"), Width: signal.New("80"), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(scene.EventContext) { widgets.SetTheme(widgets.LightTheme) })}),
							// 当前主题名：dynChild 读 Context，切换后自动重绘。
							scene.Render(scene.Template{Ops: []scene.Op{
								{Code: scene.OpElem, Arg: "span"},
								{Code: scene.OpAttr, Key: "font-size", Arg: "14"},
								{Code: scene.OpAttr, Key: "color", Arg: "#cbd5e1"},
								{Code: scene.OpChildText, Arg: "当前主题: "},
								{Code: scene.OpClose},
							}}),
							// 主题名动态值单独一个 span（dynChild 插槽读 UseTheme）。
							scene.Render(scene.Template{Ops: []scene.Op{
								{Code: scene.OpElem, Arg: "span"},
								{Code: scene.OpAttr, Key: "font-size", Arg: "14"},
								{Code: scene.OpAttr, Key: "weight", Arg: "bold"},
								{Code: scene.OpDynAttr, Key: "color", Slot: 0},
								{Code: scene.OpDynChild, Slot: 1},
								{Code: scene.OpClose},
							}, N: 2},
								func() any { return widgets.UseToken("accent")() },
								func() any { return widgets.UseTheme()().Name },
							),
						}
					},Align:Signal.New(""),Justify:Signal.New(""),}),
				// 主题强调色块：dynAttr(bg) 读 UseToken("accent")。
				scene.Render(scene.Template{Ops: []scene.Op{
					{Code: scene.OpElem, Arg: "div"},
					{Code: scene.OpAttr, Key: "width", Arg: "120"},
					{Code: scene.OpAttr, Key: "height", Arg: "28"},
					{Code: scene.OpAttr, Key: "border-radius", Arg: "8"},
					{Code: scene.OpDynAttr, Key: "bg", Slot: 0},
					{Code: scene.OpClose},
				}, N: 1}, func() any { return widgets.UseToken("accent")() }),
			}
		},Align:Signal.New(""),Justify:Signal.New(""),})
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

// box 把一个子树包进带自定义样式（如 absolute 定位）的 div。
func box(child *scene.Instance, styles map[string]any) *scene.Instance {
	ops := []scene.Op{{Code: scene.OpElem, Arg: "div"}}
	// 稳定顺序输出，保证模板结构一致。
	for _, k := range []string{"position", "top", "right", "bottom", "left", "width", "height", "bg", "border-radius", "color", "font-size"} {
		if v, ok := styles[k]; ok {
			ops = append(ops, scene.Op{Code: scene.OpAttr, Key: k, Arg: fmt.Sprintf("%v", v)})
		}
	}
	ops = append(ops, scene.Op{Code: scene.OpDynChild, Slot: 0}, scene.Op{Code: scene.OpClose})
	return scene.Render(scene.Template{Ops: ops, N: 1}, func() any { return child })
}
