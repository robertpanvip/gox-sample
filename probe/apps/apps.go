// Package apps 是 gox-sample 的真实应用注册表。
//
// 阶段 3 目标：让 AI 通过 gox-probe 运行「真实应用」而非声明式假树。
// 这里的每个 AppBlueprint.Build 都返回 *gxscene.Instance，由后端走
// gxapp.OpenWith + app.Render(build) 完整生命周期装载（signal/effect/首帧
// 绘制都走正常链路）。
//
// 注册来源：
//   - playground：来自 github.com/robertpanvip/gox-playground/ui，是用 GX
//     自举的真实编辑器应用（227 节点、多 signal、data-action 工具栏）。
//   - dashboard / filemanager：用 gxscene.Template + signal 构建的复杂交互
//     场景，点击经真实 OpEvent handler 触发 signal，走完整响应式重渲染。
package apps

import (
	"fmt"
	"strconv"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	Signal "github.com/robertpanvip/gox-core/runtime/signal"
	"github.com/robertpanvip/gox-core/runtime/probe"
	playground "github.com/robertpanvip/gox-playground/ui"
)

// RegisterAll 把所有真实应用注册到 probe 全局注册表。由 gox-probe 在启动时调用。
func RegisterAll() error {
	blueprints := []*probe.AppBlueprint{
		{
			Name: "playground", Title: "GX Playground (编辑器)",
			Width: 1400, Height: 860, Kind: "gx",
			Note: "GX 自举编辑器：多 signal、data-action 工具栏、示例列表、实时预览",
			Build: func() any { return playground.Playground() },
		},
		{
			Name: "playground-compact", Title: "GX Playground (紧凑)",
			Width: 420, Height: 820, Kind: "gx",
			Note: "窄屏单列布局，用于响应式/折叠自动化",
			Build: func() any { return playground.PlaygroundCompact() },
		},
		{
			Name: "dashboard", Title: "交互看板 (Dashboard)",
			Width: 900, Height: 640, Kind: "gx",
			Note: "多指标卡片 + 切换标签 + 条件渲染，点击经 signal 真实重渲染",
			Build: func() any { return buildDashboard() },
		},
		{
			Name: "filemanager", Title: "文件管理器 (File Manager)",
			Width: 900, Height: 640, Kind: "gx",
			Note: "文件列表 + 选中/收藏切换，覆盖长列表与选择状态",
			Build: func() any { return buildFileManager() },
		},
	}
	for _, b := range blueprints {
		if err := probe.RegisterApp(b); err != nil {
			return fmt.Errorf("注册应用 %s: %w", b.Name, err)
		}
	}
	return nil
}

// ---------- 交互看板（真实 GX 树 + signal + OpEvent） ----------

var (
	dashTab  = Signal.New(0)
	dashLike = Signal.New(false)
)

var dashTabs = []string{"概览", "性能", "告警"}

func buildDashboard() *gxscene.Instance {
	// slot 顺序严格按 getter 列表：0..2 标签 handler，3 活跃标签文本，
	// 4 指标卡子树，5 收藏 handler，6 收藏文本。
	return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{
		{Code: gxscene.OpElem, Arg: "div"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "dashboard-root"},
		{Code: gxscene.OpAttr, Key: "flex-direction", Arg: "column"},
		{Code: gxscene.OpAttr, Key: "height", Arg: "640"},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "dash-title"},
		{Code: gxscene.OpChildText, Arg: "交互看板"},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpElem, Arg: "div"}, // tabs
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "dash-tabs"},
		{Code: gxscene.OpAttr, Key: "flex-direction", Arg: "row"},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-action", Arg: "tab-0"},
		{Code: gxscene.OpEvent, Key: "onClick", Slot: 0},
		{Code: gxscene.OpChildText, Arg: dashTabs[0]},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-action", Arg: "tab-1"},
		{Code: gxscene.OpEvent, Key: "onClick", Slot: 1},
		{Code: gxscene.OpChildText, Arg: dashTabs[1]},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-action", Arg: "tab-2"},
		{Code: gxscene.OpEvent, Key: "onClick", Slot: 2},
		{Code: gxscene.OpChildText, Arg: dashTabs[2]},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpElem, Arg: "span"}, // active
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "dash-active"},
		{Code: gxscene.OpDynChild, Slot: 3},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpDynChild, Slot: 4}, // metric card
		{Code: gxscene.OpElem, Arg: "span"}, // like
		{Code: gxscene.OpAttr, Key: "data-action", Arg: "like"},
		{Code: gxscene.OpEvent, Key: "onClick", Slot: 5},
		{Code: gxscene.OpDynChild, Slot: 6},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpClose},
	}, N: 7},
		func() any { return gxscene.Handler(func(gxscene.EventContext) { dashTab(0) }) },
		func() any { return gxscene.Handler(func(gxscene.EventContext) { dashTab(1) }) },
		func() any { return gxscene.Handler(func(gxscene.EventContext) { dashTab(2) }) },
		func() any { return "当前：" + dashTabs[dashTab()] },
		func() any { return metricCard("QPS", fmt.Sprintf("%d", 1200+dashTab()*37)) },
		func() any { return gxscene.Handler(func(gxscene.EventContext) { dashLike(!dashLike()) }) },
		func() any {
			if dashLike() {
				return "★ 已收藏"
			}
			return "☆ 收藏"
		},
	)
}

func metricCard(label, value string) *gxscene.Instance {
	return gxscene.Render(gxscene.Template{Ops: []gxscene.Op{
		{Code: gxscene.OpElem, Arg: "div"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "metric-card"},
		{Code: gxscene.OpAttr, Key: "class", Arg: "gx-metric-card"},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "metric-label"},
		{Code: gxscene.OpChildText, Arg: label},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "metric-value"},
		{Code: gxscene.OpChildText, Arg: value},
		{Code: gxscene.OpClose},
		{Code: gxscene.OpClose},
	}, N: 0})
}

// ---------- 文件管理器（真实 GX 树 + signal + OpEvent） ----------

var (
	fmSelected = Signal.New(-1)
	fmStarred  = Signal.New(false)
	fmFiles    = []string{"README.md", "main.gx", "app.go", "notes.txt", "build.sh", "config.json", "LICENSE"}
)

func buildFileManager() *gxscene.Instance {
	ops := []gxscene.Op{
		{Code: gxscene.OpElem, Arg: "div"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "fm-root"},
		{Code: gxscene.OpAttr, Key: "flex-direction", Arg: "column"},
		{Code: gxscene.OpAttr, Key: "height", Arg: "640"},
		{Code: gxscene.OpElem, Arg: "span"},
		{Code: gxscene.OpAttr, Key: "data-testid", Arg: "fm-title"},
		{Code: gxscene.OpChildText, Arg: "文件管理器"},
		{Code: gxscene.OpClose},
	}
	// 每个文件行绑定一个 onClick handler（slot = 文件索引），点击真正选中。
	for i, name := range fmFiles {
		ops = append(ops,
			gxscene.Op{Code: gxscene.OpElem, Arg: "div"},
			gxscene.Op{Code: gxscene.OpAttr, Key: "class", Arg: "gx-file-row"},
			gxscene.Op{Code: gxscene.OpAttr, Key: "data-index", Arg: strconv.Itoa(i)},
			gxscene.Op{Code: gxscene.OpAttr, Key: "data-action", Arg: "select"},
			gxscene.Op{Code: gxscene.OpEvent, Key: "onClick", Slot: i},
			gxscene.Op{Code: gxscene.OpChildText, Arg: name},
			gxscene.Op{Code: gxscene.OpClose},
		)
	}
	starSlot := len(fmFiles)
	ops = append(ops,
		gxscene.Op{Code: gxscene.OpElem, Arg: "span"},
		gxscene.Op{Code: gxscene.OpAttr, Key: "data-testid", Arg: "fm-selected"},
		gxscene.Op{Code: gxscene.OpDynChild, Slot: starSlot},
		gxscene.Op{Code: gxscene.OpClose},
		gxscene.Op{Code: gxscene.OpElem, Arg: "span"},
		gxscene.Op{Code: gxscene.OpAttr, Key: "data-action", Arg: "star"},
		gxscene.Op{Code: gxscene.OpEvent, Key: "onClick", Slot: starSlot + 1},
		gxscene.Op{Code: gxscene.OpAttr, Key: "data-testid", Arg: "fm-star-label"},
		gxscene.Op{Code: gxscene.OpDynChild, Slot: starSlot + 2},
		gxscene.Op{Code: gxscene.OpClose},
		gxscene.Op{Code: gxscene.OpClose},
	)

	getters := make([]func() any, 0, len(fmFiles)+3)
	for i := range fmFiles {
		idx := i
		getters = append(getters, func() any {
			return gxscene.Handler(func(gxscene.EventContext) { fmSelected(idx) })
		})
	}
	getters = append(getters,
		func() any {
			sel := "未选中"
			if i := fmSelected(); i >= 0 && i < len(fmFiles) {
				sel = "选中：" + fmFiles[i]
			}
			return sel
		},
		func() any { return gxscene.Handler(func(gxscene.EventContext) { fmStarred(!fmStarred()) }) },
		func() any {
			if fmStarred() {
				return "★ 已收藏"
			}
			return "☆ 未收藏"
		},
	)
	return gxscene.Render(gxscene.Template{Ops: ops, N: len(getters)}, getters...)
}
