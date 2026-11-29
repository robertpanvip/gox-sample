package main

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 界面结构对比：完成项行应带 text-decoration:line-through（RN textDecorationLine）。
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

func TestTodo_ViewDecoration(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_todo_view(handler)

	var decorations []string
	collect(inst.Root(), "text-decoration", &decorations)

	// 应恰好有一处 line-through（完成项），对齐 RN 完成项样式。
	count := 0
	for _, d := range decorations {
		if d == "line-through" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("line-through 出现 %d 次, want 1（仅完成项）; decorations=%v", count, decorations)
	}
}
