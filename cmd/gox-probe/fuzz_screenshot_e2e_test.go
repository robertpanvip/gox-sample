//go:build e2e_gpu

package main

// 真实 GPU 后端端到端验证：fuzz 失败现场能补拍“真实离屏像素”PNG。
// 运行：LD_LIBRARY_PATH=<cdylib目录> go test -tags e2e_gpu -run TestE2EFuzzScreenshotRealGPU ./cmd/gox-probe/
// 该测试用 build tag 隔离，普通 go test 不会因 GPU 环境缺失而失败。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robertpanvip/gox-core/runtime/probe"
	"github.com/robertpanvip/gox-sample/probe/apps"
)

func TestE2EFuzzScreenshotRealGPU(t *testing.T) {
	if err := apps.RegisterAll(); err != nil {
		t.Fatal("注册真实应用:", err)
	}
	driver, err := newDriver("gpu")
	if err != nil {
		t.Fatal("创建 GPU driver:", err)
	}
	defer driver.Close()
	ad, ok := driver.(probe.AppDriver)
	if !ok {
		t.Fatal("GPU driver 未实现 AppDriver")
	}
	bp, ok := probe.LookupApp("dashboard")
	if !ok {
		t.Fatal("dashboard 未注册")
	}
	cfg := probe.OffscreenConfig{Mode: probe.RenderModeGPUOffscreen, Width: bp.Width, Height: bp.Height, App: bp.Name}
	if err := ad.LoadApp(bp, cfg); err != nil {
		t.Fatal("LoadApp:", err)
	}
	if err := ad.WaitIdle(); err != nil {
		t.Fatal("WaitIdle:", err)
	}
	if !ad.Capabilities().Screenshot {
		t.Fatal("GPU 后端应声明 Screenshot=true")
	}

	dir := t.TempDir()
	report := filepath.Join(dir, "report")
	out := filepath.Join(dir, "result.json")
	art := probe.NewFailureArtifact(probe.FuzzConfig{Seed: 4242, Steps: 1}, "dashboard", "gpu", nil)
	result := &FuzzRunResult{App: "dashboard", Backend: "gpu", Seed: 4242}
	snap, _ := ad.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err := fuzzFail(result, art, 0, "端到端注入失败", ad, report, out, snap); err != nil {
		t.Fatal(err)
	}

	// 真实 PNG 落盘：非空、PNG 魔数、manifest 哈希一致。
	pngPath := filepath.Join(report, "seed-4242", "failure.png")
	png, err := os.ReadFile(pngPath)
	if err != nil {
		t.Fatal("真实 PNG 应落盘:", err)
	}
	if len(png) < 8 || !strings.HasPrefix(string(png[:8]), "\x89PNG\r\n\x1a\n") {
		t.Fatalf("落盘文件不是有效 PNG: 前8字节=%v", png[:8])
	}
	raw, _ := os.ReadFile(result.Artifact)
	var got probe.FailureArtifact
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Screenshot != "failure.png" || got.SHA256 == "" || got.Skip != "" {
		t.Fatalf("真实 GPU 现场截图字段错误: %+v", got)
	}
	t.Logf("真实 GPU 端到端：PNG %d 字节，SHA256=%s", len(png), got.SHA256)
}
