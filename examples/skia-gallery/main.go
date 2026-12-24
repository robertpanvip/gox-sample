// GX 组件库 Gallery（V2 rustbackend）：展示全部预制组件。
// 受控状态用 signal 持有，交互（勾选/切换/选择/滑块）通过 widgets.Bind* 回写。
package main

import (
	Signal "github.com/robertpanvip/gox-core/runtime/signal"
	"os"

	rb "github.com/gox-projects/gox-backend/rust/go"
	app "github.com/robertpanvip/gox-core/runtime/app"
	scene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
	widgets "github.com/robertpanvip/gox-core/widgets"
)

// toAnySlice 把子树列表转成 host 约定的 []any（embedValue 只识别该切片类型）。
func toAnySlice(kids []*scene.Instance) []any {
	out := make([]any, len(kids))
	for i, k := range kids {
		out[i] = k
	}
	return out
}

// col 构造纵向容器，children getter 固定返回给定子树列表。
func col(width string, gap string, kids ...*scene.Instance) *scene.Instance {
	anyKids := toAnySlice(kids)
	return widgets.Col(widgets.FlexProps{Width:Signal.New(width),Gap:Signal.New(gap),Children:func() any { return anyKids },Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),})
}

// row 构造横向容器。
func row(gap string, kids ...*scene.Instance) *scene.Instance {
	anyKids := toAnySlice(kids)
	return widgets.Row(widgets.FlexProps{Gap:Signal.New(gap),Children:func() any { return anyKids },Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),Width:Signal.New(""),})
}

// section 给内容加一个小标题，模拟组件分组。
func section(title string, child *scene.Instance) *scene.Instance {
	return col("380", "5",
		widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return title }), Tone: signal.New("cyan"), Size: signal.New("12"), Weight: signal.New("bold"), Align: signal.New("")}),
		child,
	)
}

func noopHandler() scene.Handler {
	return scene.Handler(func(scene.EventContext) {})
}

func main() {
	// ---- 受控状态 ----
	text := signal.New("你好，Gox")
	agree := signal.New(true)
	notify := signal.New(false)
	radio := signal.New("b")
	selected := signal.New("")
	selectState := widgets.NewPopoverState(false)
	segment := signal.New("day")
	tab := signal.New("overview")
	volume := signal.New(60.0)
	// GX_DEMO_MODAL=1 让模态框初始打开（截图/演示用）；GX_DEMO_PORTAL=1 显示传送门提示。
	modalState := widgets.NewModalState(os.Getenv("GX_DEMO_MODAL") == "1")
	portalShown := signal.New(os.Getenv("GX_DEMO_PORTAL") == "1")

	// ===== 左栏：表单与交互 =====
	leftCol := col("406", "10",
		section("按钮 Buttons", row("8",
			widgets.Button(widgets.ButtonProps{Label: signal.New("主操作"), Variant: signal.New("primary"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: noopHandler()}),
			widgets.Button(widgets.ButtonProps{Label: signal.New("次要"), Variant: signal.New("secondary"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: noopHandler()}),
			widgets.Button(widgets.ButtonProps{Label: signal.New("危险"), Variant: signal.New("danger"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: noopHandler()}),
		)),
		section("输入框 Input", widgets.Input(widgets.InputProps{Id: signal.New(""), Value: signal.Computed(func() string { return text() }), Placeholder: signal.New("点此输入…"), Width: signal.New("380"), Tone: signal.New(""), Icon: signal.New(""), OnInput: widgets.BindInput(func(s string) { text(s) })})),
		section("勾选 Checkbox / 开关 Switch", col("380", "10",
			widgets.Checkbox(widgets.CheckboxProps{Checked:Signal.Computed(func() bool { return agree() }),OnChange:widgets.BindBool(func(v bool) { agree(v) }),Label:Signal.New("我已阅读并同意条款"),Tone:Signal.New(""),}),
			widgets.Switch(widgets.SwitchProps{Checked:Signal.Computed(func() bool { return notify() }),OnChange:widgets.BindBool(func(v bool) { notify(v) }),Label:Signal.New("开启消息通知"),Tone:Signal.New(""),}),
		)),
		section("单选 RadioGroup", widgets.RadioGroup(widgets.RadioGroupProps{Value:Signal.Computed(func() string { return radio() }),Options:[]widgets.Option{
				{Label: "标准版", Value: "a"},
				{Label: "专业版", Value: "b"},
				{Label: "企业版（暂不可用）", Value: "c", Disabled: true},
			},OnChange:widgets.BindValue(func(v string) { radio(v) }),Direction:Signal.New(""),Tone:Signal.New(""),Gap:Signal.New(""),})),
		section("下拉 Select", widgets.Select(widgets.SelectProps{Value:Signal.Computed(func() string { return selected() }),Options:[]string{"苹果 Apple", "香蕉 Banana", "橙子 Orange"},OnChange:widgets.BindValue(func(v string) { selected(v) }),State:selectState,Placeholder:Signal.New("选择一种水果"),Width:Signal.New("200"),MenuWidth:Signal.New(""),Tone:Signal.New(""),Placement:Signal.New(""),Disabled:Signal.New(false),})),
		section("滑块 Slider", widgets.Slider(widgets.SliderProps{Value:Signal.Computed(func() float64 { return volume() }),OnChange:widgets.BindNumber(func(v float64) { volume(v) }),Min:0,Max:100,Step:5,Width:"300",Tone:Signal.New("cyan"),Label:Signal.New("音量"),})),
	)

	// ===== 右栏：展示与反馈 =====
	rightCol := col("406", "10",
		section("分段 Segmented / 标签 Tabs", col("380", "10",
			widgets.Segmented(widgets.SegmentedProps{Value:Signal.Computed(func() string { return segment() }),Segments:[]widgets.Option{
					{Label: "日", Value: "day"}, {Label: "周", Value: "week"}, {Label: "月", Value: "month"},
				},OnChange:widgets.BindValue(func(v string) { segment(v) }),Tone:Signal.New(""),Width:Signal.New(""),}),
			widgets.Tabs(widgets.TabsProps{Value:Signal.Computed(func() string { return tab() }),Tabs:[]widgets.Option{
					{Label: "概览", Value: "overview"}, {Label: "明细", Value: "detail"},
				},OnChange:widgets.BindValue(func(v string) { tab(v) }),Panels:[]func() any{
					func() any {
						return widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "这里是概览内容" }), Tone: signal.New("muted"), Size: signal.New("13"), Weight: signal.New(""), Align: signal.New("")})
					},
					func() any {
						return widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "这里是明细内容" }), Tone: signal.New("muted"), Size: signal.New("13"), Weight: signal.New(""), Align: signal.New("")})
					},
				},Tone:Signal.New(""),Width:Signal.New(""),TabWidth:Signal.New(""),}),
		)),
		section("统计 Stat", row("10",
			widgets.Stat(widgets.StatProps{Value: signal.Computed(func() string { return "12,345" }), Label: signal.Computed(func() string { return "今日访问" }), Delta: signal.Computed(func() string { return "+8.2%" }), Tone: signal.New("green"), Width: signal.New("192")}),
			widgets.Stat(widgets.StatProps{Value: signal.Computed(func() string { return "3.6%" }), Label: signal.Computed(func() string { return "转化率" }), Delta: signal.Computed(func() string { return "-0.4%" }), Tone: signal.New("orange"), Width: signal.New("192")}),
		)),
		section("标签 Tag / 头像 Avatar", row("8",
			widgets.Tag(widgets.TagProps{Label: signal.Computed(func() string { return "已发布" }), Tone: signal.New("green"), Outline: signal.New(false)}),
			widgets.Tag(widgets.TagProps{Label: signal.Computed(func() string { return "草稿" }), Tone: signal.New("orange"), Outline: signal.Computed(func() bool { return true })}),
			widgets.Avatar(widgets.AvatarProps{Name:Signal.New("Alice"),Tone:Signal.New("purple"),Size:Signal.New(float64(36)),Text:Signal.New(""),}),
			widgets.Avatar(widgets.AvatarProps{Name:Signal.New("Bob"),Tone:Signal.New("info"),Size:Signal.New(float64(36)),Text:Signal.New(""),}),
		)),
		section("提示 Alert", widgets.Alert(widgets.AlertProps{Title: signal.Computed(func() string { return "系统提示" }), Message: signal.Computed(func() string { return "组件库已就绪，点击左侧控件体验交互。" }), Tone: signal.New("info"), Width: signal.New("380")})),
		section("进度 Progress / 徽章 Badge", col("380", "10",
			widgets.Progress(widgets.ProgressProps{Value: signal.Computed(func() int { return int(volume()) }), Width: signal.New("300"), Tone: signal.New("cyan"), Label: signal.Computed(func() string { return "加载进度" })}),
			row("8",
				widgets.Badge(widgets.BadgeProps{Label: signal.Computed(func() string { return "12 条" }), Tone: signal.New("purple"), Dot: signal.Computed(func() bool { return true })}),
				widgets.Badge(widgets.BadgeProps{Label: signal.Computed(func() string { return "在线" }), Tone: signal.New("green"), Dot: signal.Computed(func() bool { return true })}),
			),
		)),
		section("空状态 Empty / 骨架 Skeleton", row("10",
			widgets.EmptyState(widgets.EmptyStateProps{Icon: signal.New(""), Title: signal.Computed(func() string { return "暂无数据" }), Description: signal.Computed(func() string { return "稍后再来看看" }), Width: signal.New("240")}),
			col("130", "8",
				widgets.Skeleton(widgets.SkeletonProps{Tone: signal.New(""), Width: signal.New("130"), Height: signal.New("14"), Radius: signal.New("")}),
				widgets.Skeleton(widgets.SkeletonProps{Tone: signal.New(""), Width: signal.New("100"), Height: signal.New("14"), Radius: signal.New("")}),
				widgets.Skeleton(widgets.SkeletonProps{Tone: signal.New(""), Width: signal.New("120"), Height: signal.New("14"), Radius: signal.New("")}),
			),
		)),
		section("浮层 Modal / Portal", col("380", "8",
			widgets.Button(widgets.ButtonProps{Label: signal.New("打开模态框"), Variant: signal.New("primary"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(scene.EventContext) { modalState.Open() })}),
			widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "Modal 视口居中 · Portal 脱离父级裁剪" }), Tone: signal.New("muted"), Size: signal.New("12"), Weight: signal.New(""), Align: signal.New("")}),
		)),
	)

	handle := app.Use(rb.NewBackend()) // V2 接入层：gx.use(Backend) 接口值注入
	app, err := handle.Render(func() any {
		return widgets.Col(widgets.FlexProps{Width:Signal.New("860"),Height:"1040",Padding:"18",Gap:Signal.New("12"),Bg:widgets.ThemeBg,Children:func() any {
				return []any{
					col("824", "3",
						widgets.Heading(widgets.HeadingProps{Value: signal.Computed(func() string { return "GX 组件库 · Gallery" }), Level: signal.New(1), Tone: signal.New("cyan")}),
						widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "预制控件 · signal 驱动 · 跨后端一致语义" }), Tone: signal.New("muted"), Size: signal.New("13"), Weight: signal.New(""), Align: signal.New("")}),
					),
					widgets.Divider(widgets.DividerProps{Width: signal.New("824")}),
					row("12", leftCol, rightCol),
					// 模态框：默认关闭，点"打开模态框"按钮弹出。
					widgets.Modal(widgets.ModalProps{State:modalState,Title:Signal.New("确认删除"),Width:Signal.New("400"),Content:func() any {
							return col("352", "8",
								widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "确定要删除这个项目吗？此操作不可撤销。" }), Tone: signal.New("text"), Size: signal.New("14"), Weight: signal.New(""), Align: signal.New("")}),
								widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "删除后数据将无法恢复，请谨慎操作。" }), Tone: signal.New("muted"), Size: signal.New("12"), Weight: signal.New(""), Align: signal.New("")}),
							)
						},Actions:func() any {
							return row("8",
								widgets.Button(widgets.ButtonProps{Label: signal.New("取消"), Variant: signal.New(""), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(scene.EventContext) { modalState.Close() })}),
								widgets.Button(widgets.ButtonProps{Label: signal.New("删除"), Variant: signal.New("danger"), Width: signal.New(""), Height: signal.New(""), Icon: signal.New(""), OnClick: scene.Handler(func(scene.EventContext) { modalState.Close() })}),
							)
						},Scrim:Signal.New(""),}),
					// 传送门：右侧浮层提示（演示脱离父级裁剪，自定 absolute 定位）。
					widgets.Portal(widgets.PortalProps{Open:func() bool { return portalShown() },Children:func() any {
							return widgets.Col(widgets.FlexProps{Position:"absolute",Left:"480",Top:"955",Bg:widgets.AppleMaterialReg,BorderRadius:widgets.RadiusCard,Border:widgets.AppleHairline,BorderWidth:"1",BoxShadow:widgets.ShadowFloat,Padding:"14",Gap:Signal.New("4"),Children:func() any {
									return []any{
										widgets.Text(widgets.TextProps{Value: signal.Computed(func() string { return "✓ 已保存到 iCloud" }), Tone: signal.New("green"), Size: signal.New("13"), Weight: signal.New("bold"), Align: signal.New("")}),
									}
								},Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),Width:Signal.New(""),})
						},}),
				}
			},Align:Signal.New(""),AlignItems:Signal.New(""),Justify:Signal.New(""),})
	}, app.WindowConfig{Title: "GX 组件库 Gallery", Width: 860, Height: 1040})
	if err != nil {
		panic(err)
	}
	defer handle.Close() // Handle.Close 级联：窗口 Close + 后端 Shutdown

	win := handle.WindowOf(app).(*rb.Window)
	win.BindApp(app) // GRX3 增量流：Render 后建基线，signal 更新走 delta

	// 输入接线（Rust 端命中/IME → 场景树）：click 冒泡派发、焦点与受控 Input 命令，
	// 与 desktop-demo / playground-desktop 同一翻译层模式。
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
		case "click":
			if n := findNode(app, ev.NodeID); n != nil {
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

	handle.Run() // Host 唯一主循环（P4 目标态）
}

// findNode 在当前帧场景树里按 NodeID 找节点（click/焦点事件定位用）。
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
