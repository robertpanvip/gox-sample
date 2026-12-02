package main

// offscreen_probe_test.go —— 真实 desktop-demo(PULSE) app 的 probe 自动化测试。
//
// 复用 main.go 的 newPulseApp() 真实 build（与桌面/离屏入口同源），把回归从
// 「只检查 PNG 存在」升级为结构化断言，自动抓住：
//   - 文字丢失（PULSE/LIVE/REQUESTS/UPTIME/99.98% 等文本锚点 + Trace text 指令）
//   - 布局崩溃（非零 rect 计数）
//   - 非确定性（固定时钟下两次独立渲染的截图像素 + 节点树 Golden Diff）
//
// PULSE 离屏模式固定时钟、不启动数据流 goroutine，count=42/doubled=84 等
// 派生值确定，故可做严格 Golden。本 app 已单轨到 GPU 离屏（llvmpipe 软件模拟），不再维护 Skia CPU 光栅。

import (
	"path/filepath"
	"testing"

	rb "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-core/runtime/probe"
)

const (
	pulseProbeW    = 760
	pulseProbeH    = 640
	pulseFixedNano = 1700000000000000000
)

// pulseTextAnchors 是真实 PULSE 看板首屏必然出现的文本锚点。
var pulseTextAnchors = []string{
	"PULSE", "LIVE", "REQUESTS", "THROUGHPUT", "UPTIME", "99.98%",
	"SYSTEM LOAD", "OPERATOR CONSOLE", "+ BOOST", "CLEAR",
}

func pulseBlueprint() *probe.AppBlueprint {
	build, _, _ := newPulseApp()
	return &probe.AppBlueprint{
		Name: "desktop-demo", Title: "PULSE Dashboard",
		Width: pulseProbeW, Height: pulseProbeH, Kind: "gx", Build: build,
	}
}

func pulseGPUConfig() probe.OffscreenConfig {
	return probe.OffscreenConfig{
		Mode: probe.RenderModeGPUOffscreen, Width: pulseProbeW, Height: pulseProbeH, App: "desktop-demo",
		Determinism: probe.DeterminismConfig{FixedClockUnixNano: pulseFixedNano, DPR: 1},
	}
}

func assertPulseAnchors(t *testing.T, snap *probe.Snapshot) {
	t.Helper()
	assertions := make([]probe.Assertion, 0, len(pulseTextAnchors))
	for _, a := range pulseTextAnchors {
		assertions = append(assertions, probe.Assertion{Kind: "text", Text: a})
	}
	if ok, detail := probe.AssertAllPass(probe.AssertAll(snap, assertions)); !ok {
		t.Errorf("PULSE 文本锚点缺失: %s", detail)
	}
}

// TestPulseOffscreenGPU_RealAppAssertions 验证真实 PULSE 场景树的文本、布局、
// Trace 文字绘制与资源状态。
func TestPulseOffscreenGPU_RealAppAssertions(t *testing.T) {
	p := rb.NewGPUProbeDriver()
	defer p.Close()

	if err := p.LoadApp(pulseBlueprint(), pulseGPUConfig()); err != nil {
		t.Fatalf("LoadApp(真实 PULSE): %v", err)
	}
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "pulse.png")
	snap, err := p.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}

	assertPulseAnchors(t, snap)

	if snap.PNGSha256 == "" || len(snap.PNGSha256) != 64 {
		t.Fatalf("截图 SHA256 缺失/非法: %+v", snap)
	}

	flat := probe.FlattenTree(snap.Tree)
	nonEmpty := 0
	for _, n := range flat {
		if n.Rect != nil && n.Rect.W > 0 && n.Rect.H > 0 {
			nonEmpty++
		}
	}
	if nonEmpty < 15 {
		t.Errorf("布局异常：仅 %d 个节点有非零 rect", nonEmpty)
	}

	if snap.Trace == nil || len(snap.Trace.Frames) == 0 {
		t.Fatal("PULSE Snapshot 应携带 Trace 观测面")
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
	if snap.Resources == nil || snap.Resources.FramesDrawn < 1 {
		t.Errorf("资源状态异常: %+v", snap.Resources)
	}
}

// TestPulseOffscreenGPU_DeterministicGolden 验证固定时钟下两次独立渲染的
// 截图像素与节点树结构一致。此前从未有人对 desktop-demo 做过 Golden 断言。
func TestPulseOffscreenGPU_DeterministicGolden(t *testing.T) {
	dir := t.TempDir()
	cfg := pulseGPUConfig()
	render := func(tag string) *probe.Snapshot {
		t.Helper()
		p := rb.NewGPUProbeDriver()
		defer p.Close()
		if err := p.LoadApp(pulseBlueprint(), cfg); err != nil {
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

	td := probe.DiffTreeByOrder(a, b, 1, "gx-anchor-id")
	if !td.Equal {
		t.Errorf("固定时钟下节点树应一致: mismatch=%d ratio=%.4f entries=%v",
			td.Mismatch, td.Ratio, td.Entries)
	}
	pd := probe.DiffPixels(filepath.Join(dir, "a.png"), filepath.Join(dir, "b.png"), 0, 5)
	if !pd.Equal {
		t.Errorf("固定时钟下截图应逐像素一致: mismatch=%d/%d ratio=%.6f entries=%v",
			pd.Mismatch, pd.Total, pd.Ratio, pd.Entries)
	}
}
