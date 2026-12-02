package main

// offscreen_probe_test.go —— 真实 gox-idea app 的 probe 自动化测试。
//
// 与旧的 offscreen-regression.sh「只检查 PNG 文件存在」不同，这组测试用
// probe 的结构化断言真正验证渲染正确性，能自动抓住：
//   - 文字丢失（文本锚点断言 + Trace 的 text 绘制指令数）
//   - 节点缺失 / 结构漂移（节点树 Diff + 断言）
//   - 全挤在 0,0 / 尺寸为 0 的布局崩溃（布局合理性断言）
//   - 非确定性（固定时钟下两次独立渲染的像素 Golden Diff）
//
// 全量单轨到 GPU 离屏（llvmpipe 软件模拟）：GPU driver 已从渲染管线导出
// 全节点 rect / Trace text 计数 / Resources，与 CPU 观测面同口径，不再维护
// Skia 光栅。所有测试复用真实 ui.Playground() build + initUIForOffscreen，
// 走 gxapp.OpenWith → app.Render 完整生命周期，与桌面运行时同源。

import (
	"path/filepath"
	"strings"
	"testing"

	rb "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-core/runtime/probe"
	"github.com/robertpanvip/gox-idea/ui"
)

const (
	ideaProbeW    = 1400
	ideaProbeH    = 860
	ideaFixedNano = 1700000000000000000
)

// ideaTextAnchors 是真实 IDE 首屏必然出现的文本锚点（菜单 + 标题 + 面板 + 示例文件名）。
// 这些来自 Playground 内置示例库，不依赖磁盘目录，稳定可断言。
var ideaTextAnchors = []string{
	"File", "Edit", "View", "Navigate", "GoX IDE", "Project", "Run", "01_hello.gx",
}

// ideaBlueprint 构造真实 app 蓝图，复用与桌面/离屏入口完全相同的 build。
func ideaBlueprint() *probe.AppBlueprint {
	return &probe.AppBlueprint{
		Name: "gox-idea", Title: "GoX IDE", Width: ideaProbeW, Height: ideaProbeH, Kind: "gx",
		Build: func() any { return ui.Playground() },
	}
}

func ideaGPUConfig() probe.OffscreenConfig {
	return probe.OffscreenConfig{
		Mode: probe.RenderModeGPUOffscreen, Width: ideaProbeW, Height: ideaProbeH, App: "gox-idea",
		Determinism: probe.DeterminismConfig{FixedClockUnixNano: ideaFixedNano, DPR: 1},
	}
}

// initIdeaFixture 做与桌面 main 相同的 UI 初始化，保证测的是真实 IDE 场景树。
func initIdeaFixture() { initUIForOffscreen("") }

// textAnchorsAsAssertions 把文本锚点转成 probe 断言（backend-agnostic）。
func textAnchorsAsAssertions(anchors []string) []probe.Assertion {
	out := make([]probe.Assertion, 0, len(anchors))
	for _, a := range anchors {
		out = append(out, probe.Assertion{Kind: "text", Text: a})
	}
	return out
}

// assertTextAnchors 断言快照包含全部文本锚点，失败时汇总所有缺失项。
func assertTextAnchors(t *testing.T, snap *probe.Snapshot) {
	t.Helper()
	results := probe.AssertAll(snap, textAnchorsAsAssertions(ideaTextAnchors))
	ok, detail := probe.AssertAllPass(results)
	if !ok {
		t.Errorf("真实 IDE 文本锚点缺失: %s", detail)
	}
}

// loadIdeaGPU 装载真实 gox-idea 到 GPU 离屏；无 adapter 时 skip（不回退 CPU）。
func loadIdeaGPU(t *testing.T) *rb.GPUProbeDriver {
	t.Helper()
	p := rb.NewGPUProbeDriver()
	if err := p.LoadApp(ideaBlueprint(), ideaGPUConfig()); err != nil {
		p.Close()
		if strings.Contains(err.Error(), "无 GPU adapter") {
			t.Skipf("本环境无 GPU adapter，GPU 用例跳过（不回退 CPU）: %v", err)
		}
		t.Fatalf("LoadApp(GPU 真实 gox-idea): %v", err)
	}
	return p
}

// TestIdeaOffscreen_RealAppAssertions 对真实 app 的核心断言：文本锚点、布局合理性、
// Trace 文字绘制指令、资源状态、截图哈希。Trace 文字断言能自动抓住「文字丢失」。
func TestIdeaOffscreen_RealAppAssertions(t *testing.T) {
	initIdeaFixture()
	p := loadIdeaGPU(t)
	defer p.Close()

	cap := p.Capabilities()
	if !cap.Offscreen || !cap.AppLoading || !cap.Readback || !cap.Layout {
		t.Fatalf("GPU 后端能力声明不完整: %+v", cap)
	}
	if len(cap.RenderModes) == 0 {
		t.Fatal("GPU 后端未声明任何 RenderMode")
	}

	dir := t.TempDir()
	pngPath := filepath.Join(dir, "idea.png")
	snap, err := p.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if snap.Mode != probe.RenderModeGPUOffscreen {
		t.Fatalf("快照模式错误: %q", snap.Mode)
	}

	// 1. 文本锚点（抓文字丢失）
	assertTextAnchors(t, snap)

	// 2. 截图产物 + 哈希（真实 readback，非空 PNG）
	if snap.PNGSha256 == "" || len(snap.PNGSha256) != 64 {
		t.Fatalf("截图 SHA256 缺失/非法: %+v", snap)
	}
	if info, err := filepath.Abs(pngPath); err != nil || info == "" {
		t.Fatalf("截图路径异常: %v", err)
	}
	if snap.Frames < 1 {
		t.Errorf("未发生真实绘制: frames=%d", snap.Frames)
	}

	// 3. 布局合理性：足够多的节点有非零 rect，且带绝对坐标（GPU 导出观测面）。
	flat := probe.FlattenTree(snap.Tree)
	nonEmpty := 0
	withXY := 0
	for _, n := range flat {
		if n.Rect != nil && n.Rect.W > 0 && n.Rect.H > 0 {
			nonEmpty++
			if n.Rect.X != 0 || n.Rect.Y != 0 {
				withXY++
			}
		}
	}
	if nonEmpty < 50 {
		t.Errorf("布局异常：仅 %d 个节点有非零 rect（疑似布局崩溃）", nonEmpty)
	}
	if withXY < 20 {
		t.Errorf("GPU 布局盒绝对坐标观测面异常：仅 %d 个非零 rect 带 x/y", withXY)
	}

	// 4. Trace 绘制断言：GPU 必须真实绘制出 text 指令。
	//    这是「文字丢失」缺陷的直接证据——树里有文本但 Trace 没画，也会被抓出。
	if snap.Trace == nil || len(snap.Trace.Frames) == 0 {
		t.Fatal("Snapshot 应携带 Trace 观测面")
	}
	textOps := 0
	for _, op := range snap.Trace.Frames[0].Ops {
		if op.Kind == "text" || op.Kind == "rich-text" {
			textOps++
		}
	}
	if textOps < 10 {
		t.Errorf("Trace 文字绘制指令仅 %d 条（疑似文字未真正绘制）", textOps)
	}

	// 5. 资源状态：真实绘制至少产生 1 帧。
	if snap.Resources == nil || snap.Resources.FramesDrawn < 1 {
		t.Errorf("资源状态异常: %+v", snap.Resources)
	}
}

// TestIdeaOffscreen_DeterministicGolden 验证固定时钟下：两次独立 GPU 会话的
// 节点树 Diff 一致、截图像素 Golden Diff 一致。把「截图可重复」变成可失败断言。
func TestIdeaOffscreen_DeterministicGolden(t *testing.T) {
	initIdeaFixture()
	dir := t.TempDir()
	cfg := ideaGPUConfig()

	render := func(tag string) *probe.Snapshot {
		t.Helper()
		p := rb.NewGPUProbeDriver()
		defer p.Close()
		if err := p.LoadApp(ideaBlueprint(), cfg); err != nil {
			t.Fatalf("LoadApp(%s): %v", tag, err)
		}
		snap, err := p.Snapshot(probe.SnapshotOpts{
			Screenshot: true, PNGPath: filepath.Join(dir, tag+".png"), WithTree: true,
		})
		if err != nil {
			t.Fatalf("Snapshot(%s): %v", tag, err)
		}
		return snap
	}

	a := render("a")
	b := render("b")

	// 节点树结构 Diff：真实 app 树无 gx-name、ID 全局递增，按 DFS 顺序对齐
	// 比较 kind/text/rect/props（见 DiffTreeByOrder 注释）。
	// gx-anchor-id 是运行时 popover 计数器（popover-N），跨会话递增但与渲染无关，忽略。
	td := probe.DiffTreeByOrder(a, b, 1, "gx-anchor-id")
	if !td.Equal {
		t.Errorf("固定时钟下节点树应一致: mismatch=%d ratio=%.4f entries=%v",
			td.Mismatch, td.Ratio, td.Entries)
	}
	// 截图像素 Golden Diff（0 容差，确定性渲染必须逐像素一致）。
	pd := probe.DiffPixels(filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png"), 0, 5)
	if !pd.Equal {
		t.Errorf("固定时钟下截图应逐像素一致: mismatch=%d/%d ratio=%.6f maxDelta=%.0f entries=%v",
			pd.Mismatch, pd.Total, pd.Ratio, pd.MaxDelta, pd.Entries)
	}
}
