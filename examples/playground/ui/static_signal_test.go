package ui

import (
	"strings"
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
)

// 背景：gxscene.Prop 只把 func() any 当动态 getter。读信号的函数若被静态求值
// （foo()）传给 widgets.Text 的 value，则该值在 build 时锁定；承载 Text 的
// OpDynChild slot 返回 *Instance，bindLeaves 不为外层 getter 建 effect（Issue #1），
// 故信号变化不会刷新该文本。用真实 gxapp 接线（BindStructural + BindLeafEffects）复现。

func paintAll(inst *gxscene.Instance) string {
	return (gxscene.TextBackend{}).Paint(inst.Root())
}

// TestStatusTextFollowsEditor 验证工具栏状态文本随编辑器状态更新。
// statusText 曾静态传 EditorStatus() → build 时锁定，之后编辑不刷新。
func TestStatusTextFollowsEditor(t *testing.T) {
	SetViewport(1360, 800)
	LoadSample(0)
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = PlaygroundFull()
		inst.BindStructural(signal.Effect)
		inst.BindLeafEffects(signal.Effect)
	})
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { LoadSample(0) })

	before := EditorStatus()
	EditorSetText("line0\nline1\nsig count = 42\nline3\nline5")
	after := EditorStatus()
	if before == after {
		t.Fatalf("测试前置失败：EditorStatus 应随编辑变化（%q）", after)
	}

	painted := paintAll(inst)
	if !strings.Contains(painted, after) {
		t.Errorf("编辑后工具栏状态应显示 %q，实得全文未包含。摘要: %s", after, trunc(painted))
	}
}

// TestPreviewTitleFollowsSample 验证预览区标题随示例切换更新。
// 标题曾静态传 Samples()[SampleIndex()]... → build 时锁定为示例0，切换后不刷新。
func TestPreviewTitleFollowsSample(t *testing.T) {
	SetViewport(1360, 800)
	LoadSample(0)
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = previewPane()
		inst.BindStructural(signal.Effect)
		inst.BindLeafEffects(signal.Effect)
	})
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { LoadSample(0) })

	before := paintAll(inst)
	if !strings.Contains(before, "01 Hello GX") {
		t.Fatalf("初始应显示示例0标题，实得: %s", trunc(before))
	}
	LoadSample(1)
	after := paintAll(inst)
	if !strings.Contains(after, "02 Counter") {
		t.Errorf("切到示例1后预览标题应显示 02 Counter，实得: %s", trunc(after))
	}
}

func trunc(s string) string {
	if len(s) > 200 {
		return s[:200] + "…"
	}
	return s
}

// TestSampleRowHighlightFollowsSelection 验证示例列表行的激活色随切换更新。
// sampleRowFg(i) 读 SampleIndex()；若 OpFor 行不重建且 tone 静态求值则陈旧。
func TestSampleRowHighlightFollowsSelection(t *testing.T) {
	SetViewport(1360, 800)
	LoadSample(0)
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = sampleList()
		inst.BindStructural(signal.Effect)
		inst.BindLeafEffects(signal.Effect)
	})
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { LoadSample(0) })

	// 精确锁定激活色：初始 01 行白字(#ffffff)、02 行普通(#f5f5f7)；
	// 切到示例1后必须对调。若静态求值陈旧，两行颜色纹丝不动。
	before := paintAll(inst)
	row0Before := spanColorAfter(before, "01 Hello GX")
	row1Before := spanColorAfter(before, "02 Counter")
	if row0Before != "#ffffff" || row1Before != "#f5f5f7" {
		t.Fatalf("初始激活色前置失败: 行0=%s 行1=%s（期望 #ffffff / #f5f5f7）", row0Before, row1Before)
	}
	LoadSample(1)
	after := paintAll(inst)
	row0After := spanColorAfter(after, "01 Hello GX")
	row1After := spanColorAfter(after, "02 Counter")
	if row0After != "#f5f5f7" || row1After != "#ffffff" {
		t.Errorf("切换示例后激活色未对调: 行0 %s->%s, 行1 %s->%s（期望行0→#f5f5f7 行1→#ffffff）",
			row0Before, row0After, row1Before, row1After)
	}
}

// spanColorAfter 返回 label 之前最近的一个 color="..." 值（即该行文字 span 的颜色）。
func spanColorAfter(painted, label string) string {
	i := strings.Index(painted, label)
	if i < 0 {
		return ""
	}
	head := painted[:i]
	j := strings.LastIndex(head, `color="`)
	if j < 0 {
		return ""
	}
	val := head[j+7:]
	k := strings.IndexByte(val, '"')
	if k < 0 {
		return ""
	}
	return val[:k]
}
