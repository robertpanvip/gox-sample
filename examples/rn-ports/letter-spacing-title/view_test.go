package main

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 收集所有带 letter-spacing 的文本节点值，验证 RN 简写透传到样式层。
func collectSpacing(n *gxscene.Node, out *[]string) {
	if n == nil {
		return
	}
	if v, ok := n.Props["letter-spacing"].(string); ok {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collectSpacing(c, out)
	}
}

func TestLetterSpacingTitleView(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_letter_spacing_title_view(handler)

	var spacings []string
	collectSpacing(inst.Root(), &spacings)
	want := []string{"0", "1", "8"}
	if len(spacings) != len(want) {
		t.Fatalf("应有 %d 处 letter-spacing, got %d: %v", len(want), len(spacings), spacings)
	}
	for i := range want {
		if spacings[i] != want[i] {
			t.Errorf("line[%d] letter-spacing=%q want %q", i, spacings[i], want[i])
		}
	}
}
