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

// 界面结构对比：圆形头像（RN borderRadius:width/2 或 CSS border-radius:50%）
// 应在场景中出现百分比圆角，对齐 RN 圆形头像写法。
func TestProfile_ViewPercentRadius(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_profile_view(handler)

	var radii []string
	collect(inst.Root(), "border-radius", &radii)

	count := 0
	for _, r := range radii {
		if r == "50%" {
			count++
		}
	}
	if count < 1 {
		t.Errorf("border-radius:50%%（圆形头像）出现 %d 次, want ≥1; radii=%v", count, radii)
	}
	// 卡片容器用绝对像素圆角，不应误写成百分比。
	hasCard := false
	for _, r := range radii {
		if r == "16" {
			hasCard = true
		}
	}
	if !hasCard {
		t.Errorf("卡片容器 border-radius=16（绝对像素）缺失; radii=%v", radii)
	}
}
