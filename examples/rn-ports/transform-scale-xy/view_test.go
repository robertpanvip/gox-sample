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
	// 卡片叶节点带横向渐变背景，据此识别（与 view.gx 的 SquashCard 一致）。
	if v, ok := n.Props["transform"].(string); ok && strings.Contains(v, "scale") {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collectCardTransforms(c, out)
	}
}

// 界面结构对比：对齐 RN transform:[{scaleX:x},{scaleY:y}] 的非等比写法。
func TestTransformScaleXYView(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_transform_scale_xy_view(handler)

	var tfs []string
	collectCardTransforms(inst.Root(), &tfs)
	want := []string{
		"scaleX(1) scaleY(1)",
		"scaleX(1.6)",
		"scaleY(0.4)",
		"scaleX(-1.2) scaleY(0.7)",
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
