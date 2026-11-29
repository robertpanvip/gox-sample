package main

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

func propOf(n *gxscene.Node, key string) string {
	if n == nil || n.Props == nil {
		return ""
	}
	if v, ok := n.Props[key].(string); ok {
		return v
	}
	return ""
}

func collect(n *gxscene.Node, key string, out *[]string) {
	if n == nil {
		return
	}
	if v := propOf(n, key); v != "" {
		*out = append(*out, v)
	}
	for _, c := range n.Children {
		collect(c, key, out)
	}
}

// 界面结构对比：对齐 RN sortTypeCell 的拆分阴影写法。
func TestCardShadow_Props(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_card_shadow_view(handler)

	checks := map[string]string{
		"shadow-color":    "gray",
		"shadow-offset-x": "1.5",
		"shadow-offset-y": "1",
		"shadow-opacity":  "0.5",
		"shadow-radius":   "3",
	}
	for key, want := range checks {
		var got []string
		collect(inst.Root(), key, &got)
		if len(got) != 3 {
			t.Errorf("%s 应出现在 3 张卡片, got %d: %v", key, len(got), got)
		}
		for _, v := range got {
			if v != want {
				t.Errorf("%s 应为 %q, got %q", key, want, v)
			}
		}
	}
}
