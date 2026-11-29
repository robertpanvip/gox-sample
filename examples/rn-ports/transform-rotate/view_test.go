package main

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

func collectTransform(n *gxscene.Node, out *[]string) {
	if n == nil {
		return
	}
	if v, ok := n.Props["transform"].(string); ok && v != "" {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collectTransform(c, out)
	}
}

// 界面结构对比：对齐 RN FoodsList.js / Search.js 的 rotate(0deg) → rotate(180deg) 翻转。
func TestTransformRotateView(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_transform_rotate_view(handler)

	var angles []string
	collectTransform(inst.Root(), &angles)
	if len(angles) != 2 {
		t.Fatalf("应有 2 个 SortArrow transform, got %d: %v", len(angles), angles)
	}
	want := []string{"rotate(0deg)", "rotate(180deg)"}
	for i := range want {
		if angles[i] != want[i] {
			t.Errorf("SortArrow[%d] transform=%q want %q", i, angles[i], want[i])
		}
	}
}
