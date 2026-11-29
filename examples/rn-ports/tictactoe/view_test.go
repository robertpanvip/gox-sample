package main

import (
	"strings"
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// 界面结构对比：oracle 逐项来自 RN style.js 的 StyleSheet 定义。
// 断言 GX 场景树中对应节点的属性存在（属性进树是布局正确的前提；
// 实际布局结果由 gox-backend 的 percent-size-tictactoe 三端用例覆盖）。
func propOf(n *gxscene.Node, key string) string {
	if n == nil || n.Props == nil {
		return ""
	}
	if v, ok := n.Props[key].(string); ok {
		return v
	}
	return ""
}

// findByRole 深度优先找带 gx-role 或匹配 kind 的节点。
func findByKind(n *gxscene.Node, kind string) *gxscene.Node {
	if n == nil {
		return nil
	}
	if n.Kind == kind {
		return n
	}
	for _, c := range n.Children {
		if got := findByKind(c, kind); got != nil {
			return got
		}
	}
	return nil
}

func countCells(n *gxscene.Node) int {
	if n == nil {
		return 0
	}
	cnt := 0
	if n.Kind == "Cell" {
		cnt++
	}
	for _, c := range n.Children {
		cnt += countCells(c)
	}
	return cnt
}

func TestTicTacToe_ViewStructure(t *testing.T) {
	handler := gxscene.Handler(func(ctx gxscene.EventContext) {})
	inst := Build_tictactoe_view(handler)
	root := inst.Root()

	// GX 渲染包一层 #root，真正的 container 是它的唯一子节点。
	container := root
	if len(root.Children) == 1 && root.Kind == "#root" {
		container = root.Children[0]
	}

	// RN container: flex:1 / align-items:center / justify-content:center / padding:20 / bg #f2f2f2
	if got := propOf(container, "flex"); got != "1" {
		t.Errorf("container flex=%q want 1", got)
	}
	if got := propOf(container, "align-items"); got != "center" {
		t.Errorf("container align-items=%q want center", got)
	}
	if got := propOf(container, "justify-content"); got != "center" {
		t.Errorf("container justify-content=%q want center", got)
	}
	if got := propOf(container, "padding"); got != "20" {
		t.Errorf("container padding=%q want 20", got)
	}
	if got := strings.ToLower(propOf(container, "bg")); got != "#f2f2f2" {
		t.Errorf("container bg=%q want #f2f2f2", got)
	}

	// 棋盘：找到含 flex-wrap 的节点（RN tabuleiro）。
	var board *gxscene.Node
	var walk func(*gxscene.Node)
	walk = func(n *gxscene.Node) {
		if n == nil {
			return
		}
		if propOf(n, "flex-wrap") == "wrap" {
			board = n
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	if board == nil {
		t.Fatalf("未找到棋盘节点（应有 flex-wrap:wrap）")
	}
	if got := propOf(board, "width"); got != "300" {
		t.Errorf("棋盘 width=%q want 300", got)
	}
	if got := propOf(board, "height"); got != "300" {
		t.Errorf("棋盘 height=%q want 300", got)
	}
	if got := propOf(board, "border-radius"); got != "15" {
		t.Errorf("棋盘 border-radius=%q want 15", got)
	}

	// 9 个格子组件槽（RN tabuleiro.map 渲染 9 个 TouchableOpacity）。
	if got := countCells(root); got != 9 {
		t.Errorf("格子数=%d want 9", got)
	}
}
