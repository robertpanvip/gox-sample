package main

// interaction_probe_test.go —— 真实 gox-idea(IDE) 的严格交互因果断言。
//
// 验证「左边项目树点文件 → 顶部标签栏打开对应文件标签」这条跨区因果：
// 点击左侧项目树的文件节点，顶部标签栏必须精确出现该文件对应的标签，
// 且既有标签不受影响。用位置化文本断言 (probe.AssertTextAt) 锁定区域。

import (
	"fmt"
	"strings"
	"testing"

	rb "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-core/runtime/probe"
	"github.com/robertpanvip/gox-idea/ui"
)

// 真实 IDE 布局锚点（1400×860，CSS 像素左上角原点）。
const (
	// 项目树文件节点中心（来自真实快照 rect + 半高）。
	file02X, file02Y = 155.0, 192.0 // 02_counter.gx @ (108,184,94,17)
	file03X, file03Y = 155.0, 221.0 // 03_for.gx     @ (108,213,61,17)

	// 顶部标签栏区域（点击后新增标签的位置）。
	tab01X, tab01Y = 375.0, 82.0 // "01 Hello GX.gx" @ (340,76,75,13)
	tab02X, tab02Y = 520.0, 82.0 // "02 Counter.gx"  @ (484,76,75,13)
	tab03X, tab03Y = 555.0, 82.0 // "03 For.gx"      @ (除 02 之后的新标签)
)

// ideSession 装载真实 IDE app。
func ideSession(t *testing.T) probe.AppDriver {
	t.Helper()
	// 每次会话都重新初始化全局 UI 状态，避免 signal 在会话间残留导致选中态漂移。
	initIdeaFixture()
	p := rb.NewGPUProbeDriver()
	if err := p.LoadApp(ideaBlueprint(), ideaGPUConfig()); err != nil {
		p.Close()
		t.Fatalf("LoadApp(GPU): %v", err)
	}
	return p
}

func ideClick(t *testing.T, p probe.AppDriver, x, y float64) {
	t.Helper()
	if err := p.Apply(probe.Action{Kind: "click", X: x, Y: y}); err != nil {
		t.Fatalf("click(%.0f,%.0f): %v", x, y, err)
	}
	if err := p.WaitIdle(); err != nil {
		t.Fatal(err)
	}
}

func ideSnap(t *testing.T, p probe.AppDriver) *probe.Snapshot {
	t.Helper()
	s, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestIdeaInteractionOpenFileTab 验证跨区因果：点左侧项目树的 02_counter.gx，
// 顶部标签栏必须出现 "02 Counter.gx"，且原有 "01 Hello GX.gx" 标签仍在。
func TestIdeaInteractionOpenFileTab(t *testing.T) {
	p := ideSession(t)
	defer p.Close()

	// 基线：只有 01 标签，无 02 标签。
	s0 := ideSnap(t, p)
	if r := probe.AssertTextAt(s0, tab01X, tab01Y, "01 Hello GX.gx"); !r.OK {
		t.Fatalf("基线应有 01 标签: %s", r.Detail)
	}
	if r := probe.AssertTextAt(s0, tab02X, tab02Y, ""); !r.OK {
		t.Fatalf("基线不应有 02 标签: %s", r.Detail)
	}

	// 点左侧 02_counter.gx → 顶部出现 02 Counter.gx 标签。
	ideClick(t, p, file02X, file02Y)
	s1 := ideSnap(t, p)
	if r := probe.AssertTextAt(s1, tab02X, tab02Y, "02 Counter.gx"); !r.OK {
		t.Errorf("点项目树后顶部应出现 02 Counter.gx 标签: %s", r.Detail)
	}
	// 原 01 标签不受影响。
	if r := probe.AssertTextAt(s1, tab01X, tab01Y, "01 Hello GX.gx"); !r.OK {
		t.Errorf("打开新文件后 01 标签应仍在: %s", r.Detail)
	}

	// 激活色必须跟随当前标签（曾存在的真实 bug：切换只改 activeTabName，
	// 但标签 tone 是静态求值，导致旧标签仍高亮）。02 激活=亮，01 非激活=暗。
	const (
		activeColor   = "#f5f5f7" // text token
		inactiveColor = "#a1a1a6" // muted token
	)
	tab02SpanX, tab02SpanY := 500.0, 82.0 // 02 标签图标 span（比文本区更靠左，取面积最小命中）
	tab01SpanX, tab01SpanY := 356.0, 82.0
	if c, ok := probe.PropAt(s1.Tree, tab02SpanX, tab02SpanY, "color"); !ok || c != activeColor {
		t.Errorf("激活标签 02 应为高亮色 %s，实得 %q (ok=%v)", activeColor, c, ok)
	}
	if c, ok := probe.PropAt(s1.Tree, tab01SpanX, tab01SpanY, "color"); !ok || c != inactiveColor {
		t.Errorf("非激活标签 01 应为暗色 %s，实得 %q (ok=%v)", inactiveColor, c, ok)
	}
}

// TestIdeaInteractionOpenFileTabDeterministic 验证「点文件开标签」这一交互
// 序列跑两次，终态节点树结构一致（交互后的 IDE 状态可重复）。
func TestIdeaInteractionOpenFileTabDeterministic(t *testing.T) {
	run := func() *probe.Snapshot {
		t.Helper()
		p := ideSession(t)
		defer p.Close()
		ideClick(t, p, file02X, file02Y)
		ideClick(t, p, file03X, file03Y)
		return ideSnap(t, p)
	}
	a := run()
	b := run()
	// 两个新标签都应稳定出现。
	for _, s := range []*probe.Snapshot{a, b} {
		if r := probe.AssertTextAt(s, tab02X, tab02Y, "02 Counter.gx"); !r.OK {
			t.Errorf("02 标签应稳定出现: %s", r.Detail)
		}
	}
	// gx-anchor-id 是运行时 popover 计数器，跨会话递增但与渲染无关，忽略。
	// color 不忽略——若标签激活态跨会话漂移，必须暴露为失败而非掩盖。
	d := probe.DiffTreeByOrder(a, b, 1, "gx-anchor-id")
	if !d.Equal {
		t.Errorf("同一交互序列两次节点树应一致: mismatch=%d ratio=%.4f entries=%v",
			d.Mismatch, d.Ratio, d.Entries)
	}
}

// 代码区滚动交互的锚点与工具。
const (
	gutterTopX, gutterTopY = 333.0, 115.0 // 第一个行号 "1" @ (312,104,42,22) 的中心
)

// scrollTopValue 读取真实编辑器内部滚动偏移（DebugScrollTop 直接读受控值，
// 避免用行号反推被光标跟随干扰）。
func scrollTopValue() float64 { return ui.DebugScrollTop() }

// assertGutterTop 断言代码区顶部行号区域的文本精确等于 want。
// 这是"滚动后视图确实移动了"的视觉判据，与内部 scrollTop 数值互为印证。
func assertGutterTop(t *testing.T, s *probe.Snapshot, want string) {
	t.Helper()
	if r := probe.AssertTextAt(s, gutterTopX, gutterTopY, want); !r.OK {
		t.Errorf("代码区顶部行号应为 %q: %s", want, r.Detail)
	}
}

// longSourceGX 生成足够长的示例代码（行数远超视口，确保可滚）。
func longSourceGX(n int) string {
	var b strings.Builder
	b.WriteString("package main\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "// sample line %03d with sig v%d = %d\n", i, i, i)
	}
	b.WriteString("func view() *gxscene.Instance { return nil }\n")
	return b.String()
}

// TestIdeaInteractionScrollSwitchScroll 固化用户报的交互序列：
//
//	代码区滚动 → 点左边项目树切换文件 → 再次滚动
//
// 严格断言每一跳的内部状态与视觉行号一致：
//  1. 长文档滚动后 scrollTop>0 且顶部行号离开 1；
//  2. 点项目树文件切换后（确认 active 真变了）scrollTop 归零且顶部行号回 1；
//  3. 切到长文档后再次滚动 scrollTop>0 且行号离开 1。
//
// 这能自动抓住"打开文件沿用旧滚动位置""切换后视图没回到顶部"这类真实缺陷
// （同类 bug 曾在 gox-tui 修复：全局滚动状态在 openFile 时不重置）。
func TestIdeaInteractionScrollSwitchScroll(t *testing.T) {
	p := ideSession(t)
	defer p.Close()

	// 首个标签塞入长文档，确保可滚动。
	ui.EditorSetText(longSourceGX(200))
	ui.EditorSetCursor(0, 0)
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
	// 预置切换目标 02 也是长文档：这样 maxScroll>0，若"切换归零"失效，
	// 旧 scrollTop 会真实残留（短文档会被 maxScroll=0 夹紧掩盖缺陷）。
	ui.OpenTab("02 Counter.gx", "", longSourceGX(180))
	ui.SwitchTab("01 Hello GX.gx")
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
	activeBefore := ui.ActiveTabName()

	// --- 第一跳：滚动 ---
	ui.EditorScrollLines(30)
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
	if st := scrollTopValue(); st <= 0 {
		t.Fatalf("第1跳：长文档滚动后 scrollTop 应 >0，实得 %.1f", st)
	}
	s1 := ideSnap(t, p)
	if r := probe.AssertTextAt(s1, gutterTopX, gutterTopY, "1"); r.OK {
		t.Errorf("第1跳：滚动后顶部行号不应仍为 1（视图未移动）")
	}
	t.Logf("第1跳: scrollTop=%.1f gutter顶层文本已离开 1", scrollTopValue())

	// --- 第二跳：点左边项目树切换文件 ---
	ideClick(t, p, file02X, file02Y)
	activeAfter := ui.ActiveTabName()
	if activeAfter == activeBefore {
		t.Fatalf("第2跳前置失败：点击项目树未切换 tab（仍 %q）", activeAfter)
	}
	if st := scrollTopValue(); st != 0 {
		t.Errorf("第2跳：切换到新文件后 scrollTop 应归零，实得 %.1f", st)
	}
	s2 := ideSnap(t, p)
	assertGutterTop(t, s2, "1") // 新文件从顶部显示

	// --- 第三跳：再滚动 ---
	// 当前是新开的 02（短文档，滚不动），先塞成长文档再滚，验证滚动链路在切换后仍可用。
	ui.EditorSetText(longSourceGX(180))
	ui.EditorSetCursor(0, 0)
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
	ui.EditorScrollLines(10)
	if err := p.Apply(probe.Action{Kind: "wait_idle"}); err != nil {
		t.Fatal(err)
	}
	if st := scrollTopValue(); st <= 0 {
		t.Errorf("第3跳：切换后再次滚动应生效，scrollTop 实得 %.1f", st)
	}
	s3 := ideSnap(t, p)
	if r := probe.AssertTextAt(s3, gutterTopX, gutterTopY, "1"); r.OK {
		t.Errorf("第3跳：滚动后顶部行号不应仍为 1（视图未移动）")
	}
	t.Logf("第3跳: scrollTop=%.1f", scrollTopValue())
}
