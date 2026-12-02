package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robertpanvip/gox-core/runtime/probe"
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

// shotDriver 是最小 AppDriver mock：只关心 Capabilities/Snapshot/Trace，
// 其余方法空实现。Snapshot 在请求 Screenshot 时写出真实 PNG 字节。
type shotDriver struct {
	caps    probe.Capabilities
	snapErr error
}

func (d *shotDriver) Name() string                                             { return d.caps.Backend }
func (d *shotDriver) Capabilities() probe.Capabilities                         { return d.caps }
func (d *shotDriver) Load(*gxscene.Node, int, int) error                       { return nil }
func (d *shotDriver) LoadApp(*probe.AppBlueprint, probe.OffscreenConfig) error { return nil }
func (d *shotDriver) Apply(probe.Action) error                                 { return nil }
func (d *shotDriver) Trace() (*probe.RenderTrace, error) {
	return &probe.RenderTrace{Backend: d.caps.Backend}, nil
}
func (d *shotDriver) Resources() (*probe.ResourceStats, error) { return &probe.ResourceStats{}, nil }
func (d *shotDriver) Resize(int, int) error                    { return nil }
func (d *shotDriver) Reload() error                            { return nil }
func (d *shotDriver) WaitIdle() error                          { return nil }
func (d *shotDriver) Close() error                             { return nil }
func (d *shotDriver) Snapshot(opts probe.SnapshotOpts) (*probe.Snapshot, error) {
	if d.snapErr != nil {
		return nil, d.snapErr
	}
	snap := &probe.Snapshot{Backend: d.caps.Backend}
	if opts.Screenshot {
		// 写真实 PNG 签名字节（核心关心的是文件非空 + 哈希，像素内容由后端负责）。
		if err := os.WriteFile(opts.PNGPath, pngBytes, 0644); err != nil {
			return nil, err
		}
		snap.PNGPath = opts.PNGPath
	}
	return snap, nil
}

var pngBytes = []byte{
	0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, // PNG 魔数
	0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R', // 最小 IHDR 块头（仅为非空真实字节）
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
}

func TestFuzzFailScreenshotSupported(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "result.json")
	art := probe.NewFailureArtifact(probe.FuzzConfig{Seed: 7, Steps: 2}, "app", "gpu", []probe.Action{{Kind: "click"}})
	result := &FuzzRunResult{App: "app", Backend: "gpu", Seed: 7}
	d := &shotDriver{caps: probe.Capabilities{Backend: "gpu", Screenshot: true}}

	if err := fuzzFail(result, art, 0, "测试失败", d, filepath.Join(dir, "report"), out, &probe.Snapshot{}); err != nil {
		t.Fatal(err)
	}
	// 真实 PNG 落盘于 seed-7/failure.png。
	pngPath := filepath.Join(dir, "report", "seed-7", "failure.png")
	if _, err := os.Stat(pngPath); err != nil {
		t.Fatal("支持截图时应落盘真实 PNG:", err)
	}
	// manifest 中 Screenshot/SHA256 已填，Skip 为空。
	raw, _ := os.ReadFile(result.Artifact)
	var got probe.FailureArtifact
	json.Unmarshal(raw, &got)
	if got.Screenshot != "failure.png" || got.SHA256 == "" || got.Skip != "" {
		t.Fatalf("manifest 截图字段错误: screenshot=%q sha=%q skip=%q", got.Screenshot, got.SHA256, got.Skip)
	}
	if result.Screenshot != "failure.png" {
		t.Fatalf("result 未带截图路径: %+v", result)
	}
}

func TestFuzzFailScreenshotUnsupported(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "result.json")
	art := probe.NewFailureArtifact(probe.FuzzConfig{Seed: 8, Steps: 1}, "app", "web", nil)
	result := &FuzzRunResult{App: "app", Backend: "web", Seed: 8}
	d := &shotDriver{caps: probe.Capabilities{Backend: "web", Screenshot: false}}

	if err := fuzzFail(result, art, 0, "测试失败", d, filepath.Join(dir, "report"), out, &probe.Snapshot{}); err != nil {
		t.Fatal(err)
	}
	// 无像素后端：不得有任何 PNG 文件。
	if _, err := os.Stat(filepath.Join(dir, "report", "seed-8", "failure.png")); !os.IsNotExist(err) {
		t.Fatal("无像素后端不应生成 PNG")
	}
	raw, _ := os.ReadFile(result.Artifact)
	var got probe.FailureArtifact
	json.Unmarshal(raw, &got)
	if got.Screenshot != "" || got.Skip == "" {
		t.Fatalf("无能力应诚实 Skip: screenshot=%q skip=%q", got.Screenshot, got.Skip)
	}
	if result.ScreenshotSkip == "" {
		t.Fatal("result 应带跳过原因")
	}
}

func TestFuzzFailScreenshotWriteError(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "result.json")
	art := probe.NewFailureArtifact(probe.FuzzConfig{Seed: 9, Steps: 1}, "app", "gpu", nil)
	result := &FuzzRunResult{App: "app", Backend: "gpu", Seed: 9}
	d := &shotDriver{caps: probe.Capabilities{Backend: "gpu", Screenshot: true}, snapErr: os.ErrPermission}

	if err := fuzzFail(result, art, 0, "测试失败", d, filepath.Join(dir, "report"), out, &probe.Snapshot{}); err != nil {
		t.Fatal(err)
	}
	// 截图失败：主失败原因保留，截图失败作为局部诊断记入 Skip，不伪造 Path。
	raw, _ := os.ReadFile(result.Artifact)
	var got probe.FailureArtifact
	json.Unmarshal(raw, &got)
	if got.Screenshot != "" || got.Skip == "" {
		t.Fatalf("截图失败不应伪造路径: screenshot=%q skip=%q", got.Screenshot, got.Skip)
	}
	if !strings.HasPrefix(result.Error, "测试失败") {
		t.Fatalf("主失败原因应保留: %q", result.Error)
	}
}
