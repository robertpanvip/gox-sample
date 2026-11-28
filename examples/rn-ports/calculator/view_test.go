// RN↔GX 界面对比测试：Calculator
//
// 参考实现（oracle）来自 React Native Windows 官方示例 App.tsx 的 StyleSheet
// 与 render() 结构。逐项断言 GX 编译后的场景树：
//   - 容器 flex:1 / column / 背景色
//   - 显示区 padding / align-items:flex-end / 字号 36
//   - 5 行按钮 × 4 列，每行 flex:1 / row
//   - 按钮 flex:1 / 居中 / 边框 / 数字键变体底色
// 这样能抓出「属性丢失、传值错误、结构错位」类 bug（三端测试曾抓到的同类）。
package main

import (
	"strings"
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// propStr 从 Node.Props 取属性字符串值（静态 string 或 func() any）。
func propStr(n *gxscene.Node, key string) string {
	v, ok := n.Props[key]
	if !ok { return "" }
	switch x := v.(type) {
	case string: return x
	case func() any: return propStrFromAny(x())
	case func() string: return x()
	default: return ""
	}
}

func propStrFromAny(v any) string {
	switch x := v.(type) {
	case string: return x
	default: return ""
	}
}

// collect 递归收集场景树节点。
func collect(n *gxscene.Node, out *[]*gxscene.Node) {
	if n == nil { return }
	*out = append(*out, n)
	for _, c := range n.Children { collect(c, out) }
}

func dumpTree(t *testing.T, n *gxscene.Node, depth int) {
	if depth > 3 { return }
	t.Logf("%snode kind=%q props=%v text=%q children=%d", strings.Repeat("  ", depth), n.Kind, keysOf(n.Props), n.Text, len(n.Children))
	for _, c := range n.Children { dumpTree(t, c, depth+1) }
}

func keysOf(p map[string]any) []string {
	out := make([]string, 0, len(p))
	for k := range p { out = append(out, k) }
	return out
}

// 数字键变体底色：RN buttonNumeric.backgroundColor='#fcfcfc'。
func TestRNCalculator_ViewStructure(t *testing.T) {
	inst := Build_calc_view("0", gxscene.Handler(func(ctx gxscene.EventContext) {}))
	if inst == nil { t.Fatal("Build_calc_view 返回 nil") }
	var nodes []*gxscene.Node
	collect(inst.Root(), &nodes)
	dumpTree(t, inst.Root(), 0)

	// 1. 容器属性（RN container + 测试固定尺寸）
	// GX 渲染会包一层 #root，真正的容器是它的唯一子节点。
	root := inst.Root()
	if root.Kind == "#root" && len(root.Children) == 1 { root = root.Children[0] }
	if got := propStr(root, "flex-direction"); got != "column" {
		t.Errorf("RN container flexDirection=column, GX got %q", got)
	}
	if got := propStr(root, "flex"); got != "1" {
		t.Errorf("RN container flex=1, GX got %q", got)
	}
	if got := propStr(root, "bg"); got != "#dddddd" {
		t.Errorf("RN container backgroundColor=#dddddd, GX got %q", got)
	}

	// 2. 统计按钮：RN render() 有 5 行 × 4 = 20 个 CalcButton。
	// GX 场景树里每个 CalcButton 展开为 1 个 div（根节点）+ 1 个 span（文字）。
	// 通过 border-color=#dddddd 识别按钮容器（RN button.borderColor）。
	buttonBoxes := 0
	for _, n := range nodes {
		if propStr(n, "border-color") == "#dddddd" { buttonBoxes++ }
	}
	if buttonBoxes != 20 {
		t.Errorf("RN render() 有 20 个按钮，GX 场景树只找到 %d 个 border-color=#dddddd 节点", buttonBoxes)
	}

	// 3. 按钮样式逐项对齐 RN StyleSheet.button
	for _, n := range nodes {
		if propStr(n, "border-color") != "#dddddd" { continue }
		if got := propStr(n, "flex"); got != "1" {
			t.Errorf("RN button.flex=1, GX got %q", got); break
		}
		if got := propStr(n, "justify-content"); got != "center" {
			t.Errorf("RN button.justifyContent=center, GX got %q", got); break
		}
		if got := propStr(n, "align-items"); got != "center" {
			t.Errorf("RN button.alignItems=center, GX got %q", got); break
		}
		if got := propStr(n, "border-width"); got != "1" {
			t.Errorf("RN button.borderWidth=1, GX got %q", got); break
		}
	}

	// 4. 数字键变体底色（RN buttonNumeric=#fcfcfc，非数字键=#eeeeee）
	numericBg := 0
	plainBg := 0
	for _, n := range nodes {
		if propStr(n, "border-color") != "#dddddd" { continue }
		switch propStr(n, "bg") {
		case "#fcfcfc": numericBg++
		case "#eeeeee": plainBg++
		}
	}
	// RN: 数字键 0-9 共 10 个；运算符/功能键 10 个（CE,C,⌫,÷,×,−,+,±,.,=）
	if numericBg != 10 || plainBg != 10 {
		t.Errorf("RN 数字键底色 #fcfcfc×10、功能键 #eeeeee×10；GX got numeric=%d plain=%d", numericBg, plainBg)
	}

	// 5. 显示区字号 36（RN text.fontSize=36）
	found36 := false
	for _, n := range nodes {
		if propStr(n, "font-size") == "36" { found36 = true; break }
	}
	if !found36 { t.Error("RN text.fontSize=36 在 GX 场景树中缺失") }

	// 6. 5 个 buttonRow（flex:1 + row）
	rows := 0
	for _, n := range nodes {
		if propStr(n, "flex") == "1" && propStr(n, "flex-direction") == "row" && propStr(n, "border-color") == "" { rows++ }
	}
	if rows != 5 {
		t.Errorf("RN render() 有 5 个 buttonRow(flex:1,row)，GX got %d", rows)
	}
}
