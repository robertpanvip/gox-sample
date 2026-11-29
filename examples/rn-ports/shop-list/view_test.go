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

// 界面结构对比：对齐 RN foodsCell 的 borderBottomWidth:0.5 分隔线。
func TestShopList_Dividers(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_shop_list_view(handler)

	var widths, colors []string
	collect(inst.Root(), "border-bottom-width", &widths)
	collect(inst.Root(), "border-bottom-color", &colors)

	if len(widths) != 4 {
		t.Errorf("应有 4 行商品分隔线, got %d; widths=%v", len(widths), widths)
	}
	for _, w := range widths {
		if w != "0.5" {
			t.Errorf("分隔线宽度应为 0.5, got %q", w)
		}
	}
	for _, c := range colors {
		if c != "#cccccc" {
			t.Errorf("分隔线颜色应为 #cccccc, got %q", c)
		}
	}
}
