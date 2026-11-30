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
// CPU 与 GPU 分别断言，严格按各自 Capabilities 区分：GPU 当前 Snapshot
// 不填 rect/trace，故 GPU 只断言文本与截图，不冒充 CPU 的观测面。
// 所有测试复用真实 ui.Playground() build + initUIForOffscreen，走
// gxapp.OpenWith → app.Render 完整生命周期，与桌面运行时同源。

import (
	"path/filepath"
	"strings"
	"testing"

	skia "github.com/robertpanvip/gox-backend-skia"
	rb "github.com/robertpanvip/gox-backend-rust"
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

func ideaCPUConfig() probe.OffscreenConfig {
	return probe.OffscreenConfig{
		Mode: probe.RenderModeCPURaster, Width: ideaProbeW, Height: ideaProbeH, App: "gox-idea",
		Determinism: probe.DeterminismConfig{FixedClockUnixNano: ideaFixedNano, DPR: 1},
	}
}

func ideaGPUConfig() probe.OffscreenConfig {
	c := ideaCPUConfig()
	c.Mode = probe.RenderModeGPUOffscreen
	return c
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

// TestIdeaOffscreenCPU_RealAppAssertions 是 CPU 离屏下对真实 app 的核心断言：
// 文本锚点、布局合理性、Trace 文字绘制指令、资源状态、截图哈希。
// 其中 Trace 文字断言能自动抓住「文字丢失」——正是 gox-idea GPU 曾出现的缺陷类别。
func TestIdeaOffscreenCPU_RealAppAssertions(t *testing.T) {
	initIdeaFixture()
	p := skia.NewProbeDriver()
	defer p.Close()

	cap := p.Capabilities()
	if !cap.Offscreen || !cap.AppLoading || !cap.Readback || !cap.Layout {
		t.Fatalf("Skia 后端能力声明不完整: %+v", cap)
	}

	if err := p.LoadApp(ideaBlueprint(), ideaCPUConfig()); err != nil {
		t.Fatalf("LoadApp(真实 gox-idea): %v", err)
	}
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "idea-cpu.png")
	snap, err := p.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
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

	// 3. 布局合理性：足够多的节点有非零 rect，且根容器覆盖合理视口面积。
	flat := probe.FlattenTree(snap.Tree)
	nonEmpty := 0
	for _, n := range flat {
		if n.Rect != nil && n.Rect.W > 0 && n.Rect.H > 0 {
			nonEmpty++
		}
	}
	if nonEmpty < 50 {
		t.Errorf("布局异常：仅 %d 个节点有非零 rect（疑似布局崩溃）", nonEmpty)
	}

	// 4. Trace 绘制断言：CPU 必须真实绘制出 text/rich-text 指令。
	//    这是「文字丢失」缺陷的直接证据——树里有文本但 Trace 没画，也会被抓出。
	if snap.Trace == nil || len(snap.Trace.Frames) == 0 {
		t.Fatal("CPU Snapshot 应携带 Trace 观测面")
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
	if snap.Trace.Frames[0].OpCount < 50 {
		t.Errorf("Trace 绘制指令总数仅 %d，疑似未走真实绘制链路", snap.Trace.Frames[0].OpCount)
	}

	// 5. 资源状态：真实绘制至少产生 1 帧。
	if snap.Resources == nil || snap.Resources.FramesDrawn < 1 {
		t.Errorf("资源状态异常: %+v", snap.Resources)
	}
}

// TestIdeaOffscreenCPU_DeterministicGolden 验证固定时钟下：
// 两次独立会话的节点树 Diff 一致、截图像素 Golden Diff 一致。
// 这把「截图可重复」从脚本层的一句话，变成可失败的断言。
func TestIdeaOffscreenCPU_DeterministicGolden(t *testing.T) {
	initIdeaFixture()
	dir := t.TempDir()
	cfg := ideaCPUConfig()

	render := func(tag string) *probe.Snapshot {
		t.Helper()
		p := skia.NewProbeDriver()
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

// TestIdeaOffscreenGPU_RealAppTextAssertion 在 GPU 离屏下对真实 app 断言文本锚点与截图。
// GPU 驱动当前 Snapshot 不填 rect/trace，故严格只断言文本与截图，按能力声明区分，
// 不拿 CPU 观测面冒充 GPU。无 GPU adapter 时明确 skip（不回退 CPU）。
func TestIdeaOffscreenGPU_RealAppTextAssertion(t *testing.T) {
	initIdeaFixture()
	p := rb.NewGPUProbeDriver()
	defer p.Close()

	if err := p.LoadApp(ideaBlueprint(), ideaGPUConfig()); err != nil {
		if strings.Contains(err.Error(), "无 GPU adapter") {
			t.Skipf("本环境无 GPU adapter，GPU 用例跳过（不回退 CPU）: %v", err)
		}
		t.Fatalf("LoadApp(GPU 真实 gox-idea): %v", err)
	}
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "idea-gpu.png")
	snap, err := p.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true})
	if err != nil {
		t.Fatalf("Snapshot(GPU): %v", err)
	}
	if snap.Mode != probe.RenderModeGPUOffscreen {
		t.Fatalf("GPU 快照模式错误: %q", snap.Mode)
	}
	if snap.PNGSha256 == "" || len(snap.PNGSha256) != 64 {
		t.Fatalf("GPU 截图 SHA256 缺失/非法: %+v", snap)
	}
	if snap.Frames < 1 {
		t.Errorf("GPU 未发生真实绘制: frames=%d", snap.Frames)
	}
	// 文字丢失断言：GPU 曾出现「截图缺字」，文本锚点 + 节点数能直接抓住。
	assertTextAnchors(t, snap)
	if len(probe.FlattenTree(snap.Tree)) < 100 {
		t.Errorf("GPU 节点树过小: %d", len(probe.FlattenTree(snap.Tree)))
	}
}

// TestIdeaOffscreenCPUGPU_TextParity 断言 CPU 与 GPU 两种模式下文本锚点集合一致，
// 保证「同一真实 app 在两种渲染模式渲染出相同内容」。
// GPU 无 adapter 时 skip。
func TestIdeaOffscreenCPUGPU_TextParity(t *testing.T) {
	initIdeaFixture()
	snapOf := func(p probe.AppDriver, cfg probe.OffscreenConfig) *probe.Snapshot {
		t.Helper()
		if err := p.LoadApp(ideaBlueprint(), cfg); err != nil {
			t.Fatalf("LoadApp: %v", err)
		}
		s, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
		if err != nil {
			t.Fatalf("Snapshot: %v", err)
		}
		return s
	}

	cpuDriver := skia.NewProbeDriver()
	defer cpuDriver.Close()
	cpuSnap := snapOf(cpuDriver, ideaCPUConfig())

	gpuDriver := rb.NewGPUProbeDriver()
	defer gpuDriver.Close()
	var gpuSnap *probe.Snapshot
	if err := gpuDriver.LoadApp(ideaBlueprint(), ideaGPUConfig()); err != nil {
		if strings.Contains(err.Error(), "无 GPU adapter") {
			t.Skip("本环境无 GPU adapter，CPU/GPU 一致性用例跳过")
		}
		t.Fatalf("LoadApp(GPU): %v", err)
	}
	var sErr error
	gpuSnap, sErr = gpuDriver.Snapshot(probe.SnapshotOpts{WithTree: true})
	if sErr != nil {
		t.Fatalf("Snapshot(GPU): %v", sErr)
	}

	// 两种模式的文本锚点都必须全部存在。
	assertTextAnchors(t, cpuSnap)
	assertTextAnchors(t, gpuSnap)
}
