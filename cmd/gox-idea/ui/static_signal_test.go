package ui

import (
	"strings"
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
)

// 背景：gxscene.Prop 只把 func() any 当动态 getter。读信号的函数若被静态求值
// （foo()）传给 widgets.Text 的 value/tone，则该值在 build 时锁定。又因承载
// Text 的 OpDynChild slot 返回 *Instance，bindLeaves 不为外层 getter 建 effect
// （Issue #1），故信号的任何变化都不会刷新该文本——表现为"信号变了 UI 不跟"。
//
// 本测试用真实 gxapp 接线（BindStructural + BindLeafEffects）复现该类 bug。

func paintText(inst *gxscene.Instance) string {
	return (gxscene.TextBackend{}).Paint(inst.Root())
}

// TestMemoryIndicatorFollowsMemStats 验证内存指示文本随 memStats 信号更新。
// memoryIndicator 的 value 曾静态传 memText() → build 时 memTotalMB=0 锁成空串，
// 之后 SetMemStats 注入真实数据也不会刷新。
func TestMemoryIndicatorFollowsMemStats(t *testing.T) {
	SetMemStats(0, 0)
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = memoryIndicator()
		inst.BindStructural(signal.Effect)
		inst.BindLeafEffects(signal.Effect)
	})
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { SetMemStats(0, 0) })

	before := paintText(inst)
	SetMemStats(128, 512)
	after := paintText(inst)

	if !strings.Contains(after, "128M") {
		t.Errorf("SetMemStats(128,512) 后内存指示应显示 128M，实得文本 %q（build 前 %q）",
			trunc(after), trunc(before))
	}
}

func trunc(s string) string {
	if len(s) > 120 {
		return s[:120] + "…"
	}
	return s
}
