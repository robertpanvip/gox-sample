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

// 界面结构对比：对齐 RN FoodInfo.js 的 paddingHorizontal/paddingVertical 与逐边写法。
func TestFoodInfoHeader_PaddingProps(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_food_info_header_view(handler)

	checks := map[string]int{
		"padding-horizontal": 1, // headerSection
		"padding-vertical":   1, // nutritionHeader
		"padding-left":       1,
		"padding-right":      1,
		"padding-top":        1,
	}
	for key, want := range checks {
		var got []string
		collect(inst.Root(), key, &got)
		if len(got) != want {
			t.Errorf("%s 应出现 %d 次, got %d: %v", key, want, len(got), got)
		}
	}
	// headerSection 的 paddingHorizontal:15。
	var ph []string
	collect(inst.Root(), "padding-horizontal", &ph)
	if len(ph) > 0 && ph[0] != "15" {
		t.Errorf("padding-horizontal 应为 15, got %q", ph[0])
	}
	// nutritionHeader 的 paddingVertical:15。
	var pv []string
	collect(inst.Root(), "padding-vertical", &pv)
	if len(pv) > 0 && pv[0] != "15" {
		t.Errorf("padding-vertical 应为 15, got %q", pv[0])
	}
}
