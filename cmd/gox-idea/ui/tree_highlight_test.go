package ui

// tree_highlight_test.go —— 左侧项目树"激活色"必须随选中变化即时刷新，
// 不能等到整树重建（如 Run/代码区更新）才变。
//
// 用户报：点下去之后，要等代码区域变动了，左边那行才变成激活色，感觉很卡。
// 根因：项目树行是固定 OpFor 集合（布局/性能考虑不增删），选中变化时行不重建；
// 若文字 tone 传的是静态求值结果（build 时锁定），signal 变化不会重算，
// 只有下一次整树重建（app.Render）才刷新——表现为激活色慢一拍。

import (
	"testing"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/signal"
)

// findTextNodeByLabel 在树里找文本恰好等于 label 的 text 节点。
func findTextNodeByLabel(n *gxscene.Node, label string) *gxscene.Node {
	if n == nil {
		return nil
	}
	if n.Type == gxscene.NodeText && n.Text == label {
		return n
	}
	for _, c := range n.Children {
		if got := findTextNodeByLabel(c, label); got != nil {
			return got
		}
	}
	return nil
}

// TestProjectTreeHighlightFollowsSelection 验证：只 build 一次树（模拟桌面常驻），
// 切换选中示例后，项目树对应行的文字激活色必须立即更新（signal 增量），
// 不依赖整树重建。
func TestProjectTreeHighlightFollowsSelection(t *testing.T) {
	// 选中第 0 个示例，build 一次并接线响应式（此后不再 rebuild）。
	LoadSample(0)
	// 用 CreateRoot 隔离响应式 effect，测试结束 Dispose，避免残留 effect 污染
	// 后续测试（同包其它测试也写全局示例/编辑器 signal）。
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = Playground()
		inst.BindReactive(signal.Effect)
	})
	// 清理顺序：先注销 effect，再把全局状态复位到示例 0（否则后续测试因
	// tab 已激活示例1，LoadSample(1) 走 SwitchTab 早退、不写源码）。
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { LoadSample(0) })
	root := inst.Root()

	samples := Samples()
	if len(samples) < 2 {
		t.Fatalf("示例库至少需要 2 个，实得 %d", len(samples))
	}
	_ = samples // 示例库存在性已校验；行文字用固定文件名列表
	name0, name1 := "01_hello.gx", "02_counter.gx"
	n0 := findTextNodeByLabel(root, name0)
	n1 := findTextNodeByLabel(root, name1)
	if n0 == nil || n1 == nil {
		t.Fatalf("项目树应含示例行 %q/%q, 实得 n0=%v n1=%v", name0, name1, n0 != nil, n1 != nil)
	}
	// widgets.Text 把 color 放在文本节点的父 span 上。
	color0Before := n0.Parent().Props["color"]
	color1Before := n1.Parent().Props["color"]

	// 切换到第 1 个示例：SampleIndex signal 变化，行不重建，只走叶子 effect。
	LoadSample(1)

	color0After := n0.Parent().Props["color"]
	color1After := n1.Parent().Props["color"]

	t.Logf("行0(%s) color: %s -> %s", name0, color0Before, color0After)
	t.Logf("行1(%s) color: %s -> %s", name1, color1Before, color1After)
	if color0Before == color1Before {
		t.Errorf("初始应只有一行高亮，实得两行同色 %s", color0Before)
	}
	if color0After == color0Before && color1After == color1Before {
		t.Errorf("切换选中后项目树激活色完全没变（静态求值 bug）: 行0=%s 行1=%s", color0After, color1After)
	}
	if color0After != color1Before || color1After != color0Before {
		t.Errorf("切换后激活色未对调: 行0 %s->%s, 行1 %s->%s（期望对调）",
			color0Before, color0After, color1Before, color1After)
	}
}

// TestMenuTriggerHighlightFollowsOpen 验证菜单 trigger 高亮随 OpenMenu 即时刷新。
// 回归两次修复：① tone 从静态求值改 getter；② getter 必须是 func() any
// （gxscene.Prop 只识别 func() any，func() string 会被当静态值而失效）。
func TestMenuTriggerHighlightFollowsOpen(t *testing.T) {
	var inst *gxscene.Instance
	owner := signal.CreateRoot(func(o *signal.Owner) {
		inst = Playground()
		inst.BindReactive(signal.Effect)
	})
	t.Cleanup(func() { owner.Dispose() })
	t.Cleanup(func() { SetMenu("") })

	SetMenu("")
	root := inst.Root()
	nFile := findTextNodeByLabel(root, "File")
	if nFile == nil {
		t.Fatal("菜单条应含 File")
	}
	before := nFile.Parent().Props["color"]
	SetMenu("File")
	after := nFile.Parent().Props["color"]
	if before == after {
		t.Errorf("点开 File 后 trigger 高亮未变化（tone getter 失效）: %s -> %s", before, after)
	}
}
