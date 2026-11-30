package main

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 收集所有带 margin-horizontal 的卡片节点（含值），验证 RN 简写透传到布局层。
func collectMargins(n *gxscene.Node, out *[]string) {
	if n == nil {
		return
	}
	if v, ok := n.Props["margin-horizontal"].(string); ok {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collectMargins(c, out)
	}
}

// 界面结构对比：对齐 cavos-mobile 的 marginHorizontal/marginVertical RN 简写。
func TestMarginCardInsetView(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_margin_card_inset_view(handler)

	var margins []string
	collectMargins(inst.Root(), &margins)
	want := []string{"0", "20", "20"}
	if len(margins) != len(want) {
		t.Fatalf("应有 %d 张卡片 margin-horizontal, got %d: %v", len(want), len(margins), margins)
	}
	for i := range want {
		if margins[i] != want[i] {
			t.Errorf("card[%d] margin-horizontal=%q want %q", i, margins[i], want[i])
		}
	}
}
