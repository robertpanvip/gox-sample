package main

import (
	"strings"
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

func collectCardTransforms(n *gxscene.Node, out *[]string) {
	if n == nil {
		return
	}
	// 卡片叶节点带横向渐变背景，据此识别（与 view.gx 的 EntryCard 一致）。
	if v, ok := n.Props["transform"].(string); ok && strings.Contains(v, "scale(") {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collectCardTransforms(c, out)
	}
}

// 界面结构对比：对齐 RN Investments.js mainCard 的入场 translateY/scale。
func TestTransformCardEntryView(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_transform_card_entry_view(handler)

	var tfs []string
	collectCardTransforms(inst.Root(), &tfs)
	want := []string{
		"translateY(0px) scale(1)",
		"translateY(30px) scale(0.95)",
		"translateY(14px) scale(0.6)",
	}
	if len(tfs) != len(want) {
		t.Fatalf("应有 %d 张卡片 transform, got %d: %v", len(want), len(tfs), tfs)
	}
	for i := range want {
		if tfs[i] != want[i] {
			t.Errorf("card[%d] transform=%q want %q", i, tfs[i], want[i])
		}
	}
}
