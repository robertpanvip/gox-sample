package main

// interaction_probe_test.go —— 真实 PULSE app 的严格交互因果断言。
//
// 不只是「点完没崩」，而是验证跨区域因果：点击左下的按钮，右侧/上方对应
// 数值必须精确变成推导值，无关区域必须保持不变。用位置化文本断言
// (probe.AssertTextAt) 锁定「哪个区域的文本变成了什么」，即使 UI 无稳定名称。
//
// 数据流：count=42 → REQUESTS=42, THROUGHPUT=count*2=84, LOAD=(count%50)*2=84%。
//   BOOST(+10): 42→52 → 52 / 104 / 4%
//   RESET(-10): 回到 42 → 42 / 84 / 84%
//   CLEAR: name="" → 输入框与问候语中的 operator 消失

import (
	"path/filepath"
	"strings"
	"testing"

	rb "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-core/runtime/probe"
)

// PULSE 控件与数值区域的屏幕锚点（来自真实布局，CSS 像素左上角原点）。
const (
	boostX, boostY    = 68.0, 493.0  // + BOOST 按钮中心
	resetX, resetY    = 155.0, 493.0 // - RESET 按钮中心
	clearX, clearY    = 232.0, 493.0 // CLEAR 按钮中心
	requestsX, reqY   = 100.0, 170.0 // REQUESTS 值区域
	throughputX, thrY = 310.0, 170.0 // THROUGHPUT 值区域
	uptimeX, upY      = 520.0, 170.0 // UPTIME 值区域（无关区，应恒为 99.98%）
	loadX, loadY      = 100.0, 274.0 // SYSTEM LOAD 值区域
	inputX, inputY    = 70.0, 380.0  // 输入框值区域
	greetingX, greetY = 100.0, 420.0 // 问候语动态值区域
)

// regionCheck 是一条位置化因果断言：某坐标区域应显示期望文本。
type regionCheck struct {
	name string
	x, y float64
	want string
}

// assertRegions 对一组位置断言汇总失败，一次性报告所有不符区域。
func assertRegions(t *testing.T, snap *probe.Snapshot, checks ...regionCheck) {
	t.Helper()
	for _, c := range checks {
		if r := probe.AssertTextAt(snap, c.x, c.y, c.want); !r.OK {
			t.Errorf("区域[%s]: %s", c.name, r.Detail)
		}
	}
}

// pulseSession 装载真实 PULSE app，返回可交互的 driver。
func pulseSession(t *testing.T) probe.AppDriver {
	t.Helper()
	p := rb.NewGPUProbeDriver()
	if err := p.LoadApp(pulseBlueprint(), pulseGPUConfig()); err != nil {
		p.Close()
		t.Fatalf("LoadApp: %v", err)
	}
	return p
}

// TestPulseInteractionBoostAndReset 验证 BOOST/RESET 的跨区因果与精确回滚：
// 点左下 BOOST，上方三个数值按 count=52 精确联动，无关区 UPTIME 不变；
// 再点 RESET，全部精确回到 42 基线。
func TestPulseInteractionBoostAndReset(t *testing.T) {
	p := pulseSession(t)
	defer p.Close()

	click := func(x, y float64) {
		t.Helper()
		if err := p.Apply(probe.Action{Kind: "click", X: x, Y: y}); err != nil {
			t.Fatalf("click(%.0f,%.0f): %v", x, y, err)
		}
		if err := p.WaitIdle(); err != nil {
			t.Fatal(err)
		}
	}
	snap := func() *probe.Snapshot {
		t.Helper()
		s, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// 基线：42 / 84 / 84%，UPTIME 99.98%。
	assertRegions(t, snap(),
		struct {
			name string
			x, y float64
			want string
		}{"REQUESTS 基线", requestsX, reqY, "42"},
		struct {
			name string
			x, y float64
			want string
		}{"THROUGHPUT 基线", throughputX, thrY, "84"},
		struct {
			name string
			x, y float64
			want string
		}{"LOAD 基线", loadX, loadY, "84%"},
		struct {
			name string
			x, y float64
			want string
		}{"UPTIME 基线", uptimeX, upY, "99.98%"},
	)

	// 左键 BOOST → count=52：52 / 104 / 4%，UPTIME 不变，旧值 42 消失。
	click(boostX, boostY)
	assertRegions(t, snap(),
		struct {
			name string
			x, y float64
			want string
		}{"REQUESTS 应变 52", requestsX, reqY, "52"},
		struct {
			name string
			x, y float64
			want string
		}{"THROUGHPUT 应变 104", throughputX, thrY, "104"},
		struct {
			name string
			x, y float64
			want string
		}{"LOAD 应变 4%", loadX, loadY, "4%"},
		struct {
			name string
			x, y float64
			want string
		}{"UPTIME 不应变", uptimeX, upY, "99.98%"},
	)

	// RESET → 精确回滚到 42 基线。
	click(resetX, resetY)
	assertRegions(t, snap(),
		struct {
			name string
			x, y float64
			want string
		}{"REQUESTS 应回滚 42", requestsX, reqY, "42"},
		struct {
			name string
			x, y float64
			want string
		}{"THROUGHPUT 应回滚 84", throughputX, thrY, "84"},
		struct {
			name string
			x, y float64
			want string
		}{"LOAD 应回滚 84%", loadX, loadY, "84%"},
	)
}

// TestPulseInteractionClear 验证 CLEAR 的跨区因果：点 CLEAR 后，输入框值
// 与问候语里的 operator 都应消失（name="")，而数值卡片不受影响。
func TestPulseInteractionClear(t *testing.T) {
	p := pulseSession(t)
	defer p.Close()

	s0, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		t.Fatal(err)
	}
	if r := probe.AssertTextAt(s0, inputX, inputY, "operator"); !r.OK {
		t.Fatalf("CLEAR 前输入框应有 operator: %s", r.Detail)
	}
	if r := probe.AssertTextAt(s0, greetingX, greetY, "operator"); !r.OK {
		t.Fatalf("CLEAR 前问候语应有 operator: %s", r.Detail)
	}

	if err := p.Apply(probe.Action{Kind: "click", X: clearX, Y: clearY}); err != nil {
		t.Fatalf("click CLEAR: %v", err)
	}
	if err := p.WaitIdle(); err != nil {
		t.Fatal(err)
	}
	s1, err := p.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		t.Fatal(err)
	}
	// 输入框清空后显示 placeholder；问候语动态值 operator 应消失。
	if r := probe.AssertTextAt(s1, inputX, inputY, "Type your name…"); !r.OK {
		t.Errorf("CLEAR 后输入框应显示 placeholder: %s", r.Detail)
	}
	// 问候语是 "Hello, {name} — 静态说明..."，CLEAR 后 name=""，
	// 静态说明文字仍在，故不能断言"完全无文本"——只断言动态值 operator 消失。
	if got, ok := probe.TextAt(s1.Tree, greetingX, greetY); !ok || strings.Contains(got, "operator") {
		t.Errorf("CLEAR 后问候语动态值 operator 应消失: 实际 %q (ok=%v)", got, ok)
	}
	// 数值卡片不受影响。
	assertRegions(t, s1,
		struct {
			name string
			x, y float64
			want string
		}{"REQUESTS 不受 CLEAR 影响", requestsX, reqY, "42"},
	)
}

// TestPulseInteractionIsDeterministic 验证同一交互序列跑两次，最终截图逐像素
// 一致——把「交互后状态可重复」也纳入 Golden，而不只是首屏静态。
func TestPulseInteractionIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	run := func(tag string) string {
		t.Helper()
		p := pulseSession(t)
		defer p.Close()
		for _, a := range []probe.Action{
			{Kind: "click", X: boostX, Y: boostY},
			{Kind: "click", X: boostX, Y: boostY}, // 两次 BOOST → count=62
			{Kind: "click", X: resetX, Y: resetY}, // RESET → 52
		} {
			if err := p.Apply(a); err != nil {
				t.Fatalf("Apply(%s): %v", tag, err)
			}
		}
		if err := p.WaitIdle(); err != nil {
			t.Fatal(err)
		}
		pngPath := filepath.Join(dir, tag+".png")
		if _, err := p.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: true}); err != nil {
			t.Fatal(err)
		}
		return pngPath
	}
	a := run("a")
	b := run("b")
	// 交互终态 count=52：REQUESTS=52 / THROUGHPUT=104 / LOAD=4%。
	d := probe.DiffPixels(a, b, 0, 5)
	if !d.Equal {
		t.Errorf("同一交互序列两次截图应逐像素一致: mismatch=%d/%d entries=%v",
			d.Mismatch, d.Total, d.Entries)
	}
}
