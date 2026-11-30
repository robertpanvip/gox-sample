package main

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	skia "github.com/robertpanvip/gox-backend-skia"
	"github.com/robertpanvip/gox-core/runtime/probe"
	"github.com/robertpanvip/gox-idea/ui"
)

// scenario_probe_test.go —— 按「正常操作流程」编写的端到端场景测试。
//
// 与单点因果断言不同，这里描述一个真实用户的连续操作，并把【每一步操作】
// 和【这一步之后页面应该出现的结构】都明确写进用例：
//   - 代码区 gutter 行号序列（精确反映滚动到哪）
//   - 状态栏行数 / 面包屑 / 标签（反映当前打开的是哪个文件）
//   - 内部受控 scrollTop（与视觉行号互为印证）
//
// 步骤组合起来就是一条完整操作流，任何一步页面结构与预期不符即失败。
// 重点覆盖「代码区滚动」：下滚、连续下滚、滚回顶、切换文件后再滚。

// ---- 页面结构提取（从真实快照读，不读内部状态）----

// pageStructure 是一屏的关键可视结构，全部来自 probe 快照（即页面真正画出来的东西）。
type pageStructure struct {
	Gutter    []string // 代码区 gutter 行号（自上而下）
	Status    string   // 底部状态栏 "Ln x, Col y | N lines"
	Breadcrumb string   // 面包屑 "gox-idea › 基础 › xxx.gx"
	Tabs      []string // 顶部打开的文件标签
	ScrollTop float64  // 编辑器受控滚动偏移（内部状态，与 Gutter 互为印证）
}

// readPage 从 probe 快照提取页面结构。所有文本来自真实渲染树。
func readPage(t *testing.T, p *skia.ProbeDriver) pageStructure {
	t.Helper()
	snap, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		t.Fatal(err)
	}
	type pos struct {
		y    float64
		text string
	}
	var gutters []pos
	var pg pageStructure
	for _, n := range probe.FlattenTree(snap.Tree) {
		r, txt := n.Rect, n.Text
		// 状态栏：x≈1052 y≈841，"Ln ... | N lines"
		if r != nil && r.Y > 830 && strings.Contains(txt, "Ln ") && strings.Contains(txt, "lines") {
			pg.Status = txt
		}
		// 面包屑：包含 "›" 和 ".gx"，y≈42
		if r != nil && r.Y < 96 && strings.Contains(txt, "›") && strings.Contains(txt, ".gx") {
			pg.Breadcrumb = txt
		}
		// 标签：".gx" 且 y≈76-90，排除面包屑
		if r != nil && r.Y >= 70 && r.Y < 96 && strings.Contains(txt, ".gx") && !strings.Contains(txt, "›") {
			pg.Tabs = append(pg.Tabs, txt)
		}
		// gutter：x≈312 w=42 的纯数字行号
		if r != nil && r.X >= 308 && r.X <= 316 && r.W <= 45 && allDigitString(txt) {
			gutters = append(gutters, pos{r.Y, txt})
		}
	}
	sort.Slice(gutters, func(i, j int) bool { return gutters[i].y < gutters[j].y })
	for _, g := range gutters {
		pg.Gutter = append(pg.Gutter, g.text)
	}
	sort.Strings(pg.Tabs)
	pg.ScrollTop = ui.DebugScrollTop()
	return pg
}

func allDigitString(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func seq(from, to int) []string {
	out := make([]string, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, fmt.Sprint(i))
	}
	return out
}

// check 是一条场景步骤的期望：页面结构应满足这些条件。
type check struct {
	name       string
	gutterFrom int // gutter 首行号；0 表示不检查 gutter
	gutterTo   int // gutter 末行号
	status     string
	breadcrumb string
	scrollMin  float64 // scrollTop 下界（-1 表示不检查）
	scrollMax  float64
	tabs       []string // 期望包含的标签
}

// assertPage 对一步的页面结构做完整断言，一次性报告所有不符项。
func assertPage(t *testing.T, pg pageStructure, c check) {
	t.Helper()
	if c.gutterFrom > 0 {
		want := seq(c.gutterFrom, c.gutterTo)
		if !sameStrings(pg.Gutter, want) {
			t.Errorf("[%s] gutter 行号不符:\n  期望 %v\n  实得 %v", c.name, want, pg.Gutter)
		}
	}
	if c.status != "" && pg.Status != c.status {
		t.Errorf("[%s] 状态栏不符: 期望 %q, 实得 %q", c.name, c.status, pg.Status)
	}
	if c.breadcrumb != "" && pg.Breadcrumb != c.breadcrumb {
		t.Errorf("[%s] 面包屑不符: 期望 %q, 实得 %q", c.name, c.breadcrumb, pg.Breadcrumb)
	}
	if c.scrollMin >= 0 && pg.ScrollTop < c.scrollMin {
		t.Errorf("[%s] scrollTop 应 >= %.0f, 实得 %.0f", c.name, c.scrollMin, pg.ScrollTop)
	}
	if c.scrollMax >= 0 && pg.ScrollTop > c.scrollMax {
		t.Errorf("[%s] scrollTop 应 <= %.0f, 实得 %.0f", c.name, c.scrollMax, pg.ScrollTop)
	}
	for _, want := range c.tabs {
		found := false
		for _, got := range pg.Tabs {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Errorf("[%s] 缺少标签 %q, 实得 %v", c.name, want, pg.Tabs)
		}
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// scenarioLongSource 生成 120 行长文档（112 行代码 + package/空行尾）。
func scenarioLongSource() string {
	var b strings.Builder
	b.WriteString("package main\n\n")
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&b, "sig var%03d = %d // 代码行%03d\n", i, i*10, i)
	}
	b.WriteString("func view() *gxscene.Instance { return nil }\n")
	return b.String()
}

// idle 提交当前 signal 变化为一帧（等价于桌面 bridge 的 FlushInteractive）。
func scenarioIdle(t *testing.T, p *skia.ProbeDriver) {
	t.Helper()
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
}

// initialHelloSource 是 01_hello.gx 示例的固定源码（11 行）。
const initialHelloSource = "package main\n\nimport (\n    gxscene \"github.com/robertpanvip/gox-core/runtime/scene\"\n)\n\n// sig 声明 + 裸读（编译器自动补 ()）\nsig name = \"GX\"\nfunc view() *gxscene.Instance {\n    return <div>Hello, {name}!</div>\n}"

// scenarioReset 把真实 IDE 恢复到确定的初始态。
// 因为 tabSources 是包级全局、测试间会残留（前序测试可能把长文档存进 01），
// initIdeaFixture 的 LoadSample(0) 不足以清除污染，这里显式覆盖当前文档内容。
func scenarioReset(t *testing.T, p *skia.ProbeDriver) {
	t.Helper()
	ui.LoadSample(0)                    // SampleIndex=0、active=01、面包屑 01_hello.gx
	ui.EditorSetText(initialHelloSource) // 显式恢复 01 为固定 11 行，不受残留污染
	ui.EditorSetCursor(0, 0)
	scenarioIdle(t, p)
}

// TestScenarioCodeScroll 是一条完整操作流，逐步断言页面结构。
//
//   步骤1 打开 IDE（初始 11 行示例）
//   步骤2 把当前文件替换为 124 行长文档
//   步骤3 代码区下滚 10 行
//   步骤4 代码区再下滚 40 行（累计 1100px）
//   步骤5 在滚动状态下点左侧项目树切到另一个长文档 → 必须从新文件顶部显示
//   步骤6 在新文件里再次下滚
//   步骤7 滚回顶部
//
// 每一步都写清「这之后页面应该长什么样」，滚动步骤用精确 gutter 行号序列锁定。
// 步骤5 是用户报的核心场景，目标特意用长文档避免短文档 maxScroll=0 夹紧掩盖缺陷。
func TestScenarioCodeScroll(t *testing.T) {
	p := ideSession(t)
	defer p.Close()

	// 建立确定初始态（清除测试间全局状态残留）。
	scenarioReset(t, p)

	// 步骤1：初始页面 —— 11 行示例，第 1 行在顶，无滚动。
	pg1 := readPage(t, p)
	assertPage(t, pg1, check{
		name:       "步骤1 初始页面",
		gutterFrom: 1, gutterTo: 11,
		status:     "Ln 1, Col 1  |  11 lines",
		breadcrumb: "gox-idea  ›  基础  ›  01_hello.gx",
		scrollMin:  0, scrollMax: 0,
		tabs: []string{"01 Hello GX.gx"},
	})

	// 预置：把 02_counter.gx 标签也设为长文档。这样后面"滚动中切到 02"时，
	// 目标是长文档(maxScroll>0)，不会因为短文档夹紧而掩盖"沿用旧滚动位置"缺陷。
	// 放在滚动之前做，避免准备动作重置掉 01 的滚动位置。
	// 用 SwitchTab+EditorSetText 显式覆盖，不依赖 OpenTab 更新已存在的 tab
	// （02 可能被前序测试开过，OpenTab 会走 SwitchTab 分支而不更新 source）。
	ui.OpenTab("02 Counter.gx", "", scenarioLongSource()) // 确保 02 标签存在并激活
	ui.EditorSetText(scenarioLongSource())                 // 显式写 124 行，不受残留污染
	ui.SwitchTab("01 Hello GX.gx")
	scenarioIdle(t, p)

	// 步骤2：替换为 124 行长文档 —— 状态栏行数应立刻变，视图回顶。
	ui.EditorSetText(scenarioLongSource())
	ui.EditorSetCursor(0, 0)
	scenarioIdle(t, p)
	pg2 := readPage(t, p)
	assertPage(t, pg2, check{
		name:       "步骤2 设为长文档",
		gutterFrom: 1, gutterTo: 22,
		status:     "Ln 1, Col 1  |  124 lines",
		scrollMin:  0, scrollMax: 0,
		tabs: []string{"01 Hello GX.gx"},
	})

	// 步骤3：下滚 10 行（220px）—— gutter 应从 8 起（22 - 10 + ... overscan）。
	ui.EditorScrollLines(10)
	scenarioIdle(t, p)
	pg3 := readPage(t, p)
	assertPage(t, pg3, check{
		name:       "步骤3 下滚10行",
		gutterFrom: 8, gutterTo: 32,
		status:    "Ln 1, Col 1  |  124 lines",
		scrollMin: 220, scrollMax: 220,
	})

	// 步骤4：再下滚 40 行（累计 1100px）—— gutter 应到 48 起。
	ui.EditorScrollLines(40)
	scenarioIdle(t, p)
	pg4 := readPage(t, p)
	assertPage(t, pg4, check{
		name:       "步骤4 连续下滚共50行",
		gutterFrom: 48, gutterTo: 72,
		status:    "Ln 1, Col 1  |  124 lines",
		scrollMin: 1100, scrollMax: 1100,
	})

	// 步骤5：在滚动到中部(1100px)的状态下，点左侧项目树切到另一个【长文档】标签。
	//   这是用户报的核心场景："代码区滚动 → 点左边切换 → 页面应回到新文件顶部"。
	//   02 已在预置阶段设为长文档，这里源在中部、目标可滚，真正考验"切换归零"。
	if pg := readPage(t, p); pg.ScrollTop < 1000 {
		t.Fatalf("步骤5前置失败：切换前滚动位置应仍在中部, 实得 %.0f", pg.ScrollTop)
	}
	ideClick(t, p, file02X, file02Y) // 滚动中点项目树切到 02（长文档）
	scenarioIdle(t, p)
	pg5 := readPage(t, p)
	assertPage(t, pg5, check{
		name:       "步骤5 滚动中切换到02长文档",
		gutterFrom: 1, gutterTo: 22, // 新文件必须从顶部显示，不沿用旧滚动
		status:     "Ln 1, Col 1  |  124 lines",
		breadcrumb: "gox-idea  ›  基础  ›  02_counter.gx",
		scrollMin:  0, scrollMax: 0, // 关键：切换后 scrollTop 必须归零
		tabs:       []string{"01 Hello GX.gx", "02 Counter.gx"},
	})

	// 步骤6：在新文件里再次下滚 —— 验证切换后滚动链路仍正确。
	ui.EditorScrollLines(10)
	scenarioIdle(t, p)
	pg6 := readPage(t, p)
	assertPage(t, pg6, check{
		name:       "步骤6 切换后再滚动",
		gutterFrom: 8, gutterTo: 32,
		status:    "Ln 1, Col 1  |  124 lines",
		scrollMin: 220, scrollMax: 220,
		tabs: []string{"01 Hello GX.gx", "02 Counter.gx"},
	})

	// 步骤7：滚回顶部 —— scrollTop 归 0，gutter 回到 1（相对回滚 + 夹紧路径）。
	ui.EditorScrollLines(-1000)
	scenarioIdle(t, p)
	pg7 := readPage(t, p)
	assertPage(t, pg7, check{
		name:       "步骤7 滚回顶部",
		gutterFrom: 1, gutterTo: 22,
		status:    "Ln 1, Col 1  |  124 lines",
		scrollMin: 0, scrollMax: 0,
	})
}
