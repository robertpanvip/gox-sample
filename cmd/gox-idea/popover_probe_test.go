package main

// popover_probe_test.go —— 浮层（菜单 Popover）"点击位置 ↔ 弹出位置"严格剧本测试。
//
// 用户报：popover 有些时候点击和弹出的位置不对应。本测试按【正常操作流程】
// 编写，把每一步操作与该步页面应出现的结构写清楚，从真实 probe 快照读浮层与
// 锚点 rect，验证：
//   - 点哪个 trigger，浮层就精确贴在哪个 trigger 下方（bottom-start，x 左对齐、y=锚点底+offset）
//   - 浮层引用的锚点 id 必须能匹配到树中该 trigger 的 gx-anchor-id（不飘到别处/不跑 0,0）
//   - 连续切换、关闭重开，浮层始终跟随最后点击的 trigger，不串行、不残留
//
// 任何一步页面结构与预期不符即失败，直接锁定"点击与弹出位置不对应"缺陷。

import (
	"testing"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// overlayAt 从快照里读出当前挂载的浮层（gx-role=popover）及其锚点节点。
type overlayAt struct {
	PopRect    *probe.Rect
	AnchorID   string // 浮层的 gx-anchor
	AnchorRect *probe.Rect
}

func readOverlay(t *testing.T, p probe.AppDriver) overlayAt {
	t.Helper()
	snap, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		t.Fatal(err)
	}
	var out overlayAt
	anchors := map[string]*probe.Rect{}
	for _, n := range probe.FlattenTree(snap.Tree) {
		if n.Props == nil {
			continue
		}
		if id := n.Props["gx-anchor-id"]; id != "" {
			anchors[id] = n.Rect
		}
		if n.Props["gx-role"] == "popover" {
			out.PopRect = n.Rect
			out.AnchorID = n.Props["gx-anchor"]
		}
	}
	if out.AnchorID != "" {
		out.AnchorRect = anchors[out.AnchorID]
	}
	return out
}

// 顶部菜单条 trigger：中心点击坐标 + 实测锚点矩形 + 期望浮层左上角。
// 全部来自真实 gox-idea 1400×860 首屏快照，是页面"应出现的结构"的精确描述。
const popoverOffset = 2 // menuPopup 的 offset="2"
var menuOverlaySteps = []struct {
	name    string
	x, y    float64 // 点击中心
	anchorX float64 // 该 trigger 锚点左上角 x
	anchorY float64 // 该 trigger 锚点左上角 y
}{
	{"File", 29, 15, 12, 6},
	{"Edit", 77, 15, 59, 6},
	{"View", 129, 15, 109, 6},
	{"Run", 354, 15, 336, 6},
}

// assertOverlayAt 断言：当前浮层精确贴在"所点 trigger"下方，且锚点就是该 trigger。
// 这是"点击位置 ↔ 弹出位置"的核心因果断言。clickX/clickY 是点击中心，
// 用它验证命中锚点（而非硬编码 x 指纹——Skia Hits 是 border-box、GPU
// node_boxes 是 content-box，两者 x 差几 px，硬编码无法跨后端复用）。
func assertOverlayAt(t *testing.T, p probe.AppDriver, stepName string, clickX, clickY float64) {
	t.Helper()
	ov := readOverlay(t, p)
	if ov.PopRect == nil {
		t.Errorf("[%s] 页面应出现弹出浮层，实得无浮层", stepName)
		return
	}
	if ov.AnchorRect == nil {
		t.Errorf("[%s] 浮层锚点 id=%q 未匹配到树中任何 gx-anchor-id —— 浮层飘离了触发源", stepName, ov.AnchorID)
		return
	}
	const tol = 1.0
	// 锚点矩形必须包住点击位置（证明浮层锚定的就是刚点的那个 trigger，
	// 而不是别的菜单）。两种后端的坐标口径虽差几 px，但点击都落在各自 trigger 内。
	ar := ov.AnchorRect
	if clickX < ar.X-tol || clickX > ar.X+ar.W+tol || clickY < ar.Y-tol || clickY > ar.Y+ar.H+tol {
		t.Errorf("[%s] 点击(%.0f,%.0f)未落在命中锚点矩形内 %+v —— 浮层锚错了 trigger (id=%s)",
			stepName, clickX, clickY, ar, ov.AnchorID)
	}
	// 浮层 x 必须 = 锚点 x（start 对齐）。
	if d := ov.PopRect.X - ar.X; d > tol || d < -tol {
		t.Errorf("[%s] 弹出位置与点击位置不对应（水平）: 期望浮层 x≈锚点 x=%.0f, 实得浮层 x=%.0f (偏差 %.0f)", stepName, ar.X, ov.PopRect.X, d)
	}
	// 浮层 y 必须 = 锚点底 + offset（bottom 定位）。
	wantPopY := ar.Y + ar.H + popoverOffset
	if d := ov.PopRect.Y - wantPopY; d > tol || d < -tol {
		t.Errorf("[%s] 弹出位置与点击位置不对应（垂直）: 期望浮层 y=%.0f(锚点底+offset), 实得 %.0f (偏差 %.0f)", stepName, wantPopY, ov.PopRect.Y, d)
	}
}

// TestPopoverPosition 按正常操作流程逐步验证：点每个菜单 → 浮层精确贴在该菜单下方。
func TestPopoverPosition(t *testing.T) {
	p := ideSession(t)
	defer p.Close()

	// 步骤1：初始页面无浮层（菜单未打开）。
	if ov := readOverlay(t, p); ov.PopRect != nil {
		t.Fatalf("步骤1 初始页面不应有浮层, 实得 %v", ov.PopRect)
	}

	// 步骤2~5：依次点开四个菜单，每步浮层必须贴在该 trigger 下方。
	// 点同一个菜单两次即关闭，保证下一步从干净状态开始。
	for _, s := range menuOverlaySteps {
		ideClick(t, p, s.x, s.y)
		assertOverlayAt(t, p, "步骤:点开 "+s.name, s.x, s.y)
		// 关闭：页面应回到无浮层。
		ideClick(t, p, s.x, s.y)
		if ov := readOverlay(t, p); ov.PopRect != nil {
			t.Errorf("步骤:再点 %s 应关闭浮层, 实得 %v", s.name, ov.PopRect)
		}
	}

	// 步骤6~8：连续切换场景（不关闭直接点另一个）——这是"有些时候"最易出错的路径。
	// 浮层必须跟随最后点击的 trigger，不能停留在上一个位置。
	ideClick(t, p, menuOverlaySteps[0].x, menuOverlaySteps[0].y)
	assertOverlayAt(t, p, "步骤6:切到 File", menuOverlaySteps[0].x, menuOverlaySteps[0].y)
	ideClick(t, p, menuOverlaySteps[2].x, menuOverlaySteps[2].y)
	assertOverlayAt(t, p, "步骤7:直接切到 View", menuOverlaySteps[2].x, menuOverlaySteps[2].y)
	ideClick(t, p, menuOverlaySteps[3].x, menuOverlaySteps[3].y)
	assertOverlayAt(t, p, "步骤8:直接切到 Run", menuOverlaySteps[3].x, menuOverlaySteps[3].y)

	// 步骤9：关闭后重新打开，浮层位置仍正确（无状态残留）。
	ideClick(t, p, menuOverlaySteps[3].x, menuOverlaySteps[3].y)
	if ov := readOverlay(t, p); ov.PopRect != nil {
		t.Fatalf("步骤9 关闭 Run 后不应有浮层, 实得 %v", ov.PopRect)
	}
	ideClick(t, p, menuOverlaySteps[0].x, menuOverlaySteps[0].y)
	assertOverlayAt(t, p, "步骤9:重开 File", menuOverlaySteps[0].x, menuOverlaySteps[0].y)
}

// TestPopoverSurviveFullRebuild 复现用户指出的"全量重建"路径：桌面端主题切换/
// Run/分隔条拖拽会调 app.Render(Playground) 重建整棵树。若此时菜单正打开，
// Popover 的 uid 全局递增，验证浮层仍能贴住所点 trigger，不因重建而锚点失配。
func TestPopoverSurviveFullRebuild(t *testing.T) {
	p := ideSession(t)
	defer p.Close()

	// 步骤1：点开靠右的 Run 菜单（最易暴露错位）。
	s := menuOverlaySteps[3]
	ideClick(t, p, s.x, s.y)
	assertOverlayAt(t, p, "步骤1:点开 Run", s.x, s.y)

	// 步骤2：菜单打开状态下，模拟主题切换触发 app.Render 全量重建。
	if err := p.Reload(); err != nil {
		t.Fatalf("步骤2 全量重建失败: %v", err)
	}
	// 重建后菜单应保持打开（OpenMenu 是全局 signal，不随树重建复位），
	// 浮层仍须精确贴在 Run 下方。
	assertOverlayAt(t, p, "步骤2:全量重建后", s.x, s.y)

	// 步骤3：重建后再点另一个菜单，切换仍正确。
	s2 := menuOverlaySteps[0]
	ideClick(t, p, s2.x, s2.y)
	assertOverlayAt(t, p, "步骤3:重建后切到 File", s2.x, s2.y)

	// 步骤4：再次全量重建，浮层仍在 File 下方。
	if err := p.Reload(); err != nil {
		t.Fatalf("步骤4 全量重建失败: %v", err)
	}
	assertOverlayAt(t, p, "步骤4:再重建后", s2.x, s2.y)
}
