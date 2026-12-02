package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// cmdApps 是阶段 3 的真实应用命令族：
//
//	gox-probe apps                         列出已注册真实应用
//	gox-probe apps list                    同上
//	gox-probe apps run -app dashboard \
//	    -backend gpu -script flow.json [-out result.json]
//
// apps run 走 AppDriver.LoadApp（gxapp.OpenWith + app.Render(build) 完整生命周期），
// 加载的是真实 GX 应用而非声明式假树；只有实现了 AppDriver 的后端（当前 gpu）可运行，
// 否则明确报错，不静默降级为声明式 Scene。
func cmdApps(args []string) error {
	if len(args) == 0 || args[0] == "list" {
		return listApps()
	}
	switch args[0] {
	case "run":
		return runApp(args[1:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "用法: gox-probe apps [list|run -app NAME -backend gpu -script flow.json]")
		return nil
	default:
		return fmt.Errorf("未知 apps 子命令 %q（可用 list/run）", args[0])
	}
}

func listApps() error {
	// 带离屏支持状态的清单，供 AI 判断能否运行、避免把 Unsupported 当 Pass。
	type appRow struct {
		Name       string `json:"name"`
		Title      string `json:"title"`
		Kind       string `json:"kind"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		Note       string `json:"note,omitempty"`
		Offscreen  bool   `json:"offscreen"`
		Unsupported string `json:"unsupported,omitempty"`
	}
	rows := make([]appRow, 0)
	for _, b := range probe.Apps() {
		unsupported := b.UnsupportedReason
		if b.Kind == "tui" && unsupported == "" {
			unsupported = "tui 应用不产生场景树，不可离屏"
		}
		rows = append(rows, appRow{
			Name: b.Name, Title: b.Title, Kind: b.Kind, Width: b.Width, Height: b.Height,
			Note: b.Note, Offscreen: b.Kind == "gx" && b.UnsupportedReason == "",
			Unsupported: unsupported,
		})
	}
	return writeJSON("", rows)
}

// AppRunResult 是 apps run 的结构化结果（AI 可读）。
type AppRunResult struct {
	App          string                     `json:"app"`
	AppTitle     string                     `json:"app_title,omitempty"`
	Backend      string                     `json:"backend"`
	Capabilities probe.Capabilities         `json:"capabilities"`
	RealApp      bool                       `json:"real_app"` // 是否经 AppDriver.LoadApp 加载
	Snapshots    map[string]*probe.Snapshot `json:"snapshots,omitempty"`
	Asserts      []probe.AssertResult       `json:"asserts,omitempty"`
	AssertsOK    bool                       `json:"asserts_ok"`
	AssertsMsg   string                     `json:"asserts_msg,omitempty"`
	Steps        []AppStep                  `json:"steps,omitempty"`
	// ScreenshotSkipped 记录因后端不支持像素截图而跳过的截图请求（诚实降级，不假装成功）。
	ScreenshotSkipped bool   `json:"screenshot_skipped,omitempty"`
	Note              string `json:"note,omitempty"`
	Error        string                     `json:"error,omitempty"`
	Status       string                     `json:"status"` // PASS | FAIL | UNSUPPORTED
}

type AppStep struct {
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
	OK     bool   `json:"ok"`
}

// lastActionSnapshot 返回动作后的快照（优先 "after" 标签，否则非 @begin 的最后一张）。
// 断言必须针对动作后的状态，不能随机取到基线。
func lastActionSnapshot(m map[string]*probe.Snapshot) *probe.Snapshot {
	if s, ok := m["after"]; ok && len(s.Tree) > 0 {
		return s
	}
	var fallback *probe.Snapshot
	for label, s := range m {
		if len(s.Tree) == 0 || strings.HasPrefix(label, "@begin") {
			continue
		}
		fallback = s // map 无序，取任一非基线含树快照
	}
	return fallback
}

func runApp(args []string) error {
	fs := flag.NewFlagSet("apps run", flag.ContinueOnError)
	appName := fs.String("app", "", "已注册应用名（gox-probe apps 查看）")
	backend := fs.String("backend", "gpu", "后端：gpu（当前唯一实现 AppDriver）")
	script := fs.String("script", "", "结构化交互脚本 JSON")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)

	if *appName == "" {
		return fmt.Errorf("apps run 需要 -app")
	}
	blueprint, ok := probe.LookupApp(*appName)
	if !ok {
		names := make([]string, 0)
		for _, b := range probe.Apps() {
			names = append(names, b.Name)
		}
		return fmt.Errorf("应用 %q 未注册；可用: %s", *appName, strings.Join(names, ", "))
	}
	if blueprint.UnsupportedReason != "" || blueprint.Kind == "tui" {
		return writeJSON(*out, &AppRunResult{
			App: *appName, Backend: *backend, Status: "UNSUPPORTED",
			Error: fmt.Sprintf("应用不支持离屏运行: %s", blueprint.UnsupportedReason),
		})
	}

	driver, err := newDriver(*backend)
	if err != nil {
		return err
	}
	defer driver.Close()
	appDriver, ok := driver.(probe.AppDriver)
	if !ok {
		// 诚实失败：不使用声明式 Scene 冒充真实应用。
		return writeJSON(*out, &AppRunResult{
			App: *appName, Backend: *backend, Status: "UNSUPPORTED",
			Capabilities: driver.Capabilities(),
			Error: fmt.Sprintf("后端 %q 未实现 AppDriver，无法加载真实应用（不降级为声明式假树）", *backend),
		})
	}

	caps := appDriver.Capabilities()
	result := &AppRunResult{
		App: *appName, AppTitle: blueprint.Title, Backend: *backend,
		Capabilities: caps, RealApp: true, Status: "PASS",
		AssertsOK: true, Snapshots: map[string]*probe.Snapshot{},
	}
	// 按后端声明的 RenderModes 选择离屏模式：gpu 用 gpu-offscreen，skia 用 cpu-raster，
	// web 用 dom-mirror。不猜测、不硬编码——模式来自 Capabilities，避免传错导致伪失败。
	mode := probe.RenderModeGPUOffscreen
	modes := caps.RenderModes
	if len(modes) > 0 {
		mode = modes[0]
	}
	cfg := probe.OffscreenConfig{
		Mode: mode, Width: blueprint.Width, Height: blueprint.Height,
		App: blueprint.Name,
	}
	if err := appDriver.LoadApp(blueprint, cfg); err != nil {
		result.Status, result.Error = "FAIL", fmt.Sprintf("LoadApp: %v", err)
		return writeJSON(*out, result)
	}
	// 首帧稳定：等待响应式 drain + 绘制收敛。
	if err := appDriver.WaitIdle(); err != nil {
		result.Status, result.Error = "FAIL", fmt.Sprintf("WaitIdle: %v", err)
		return writeJSON(*out, result)
	}

	// 读取交互脚本（可选：无脚本时仅做加载 + 快照 + 能力验证）。
	var flow Flow
	if *script != "" {
		raw, err := os.ReadFile(*script)
		if err != nil {
			result.Status, result.Error = "FAIL", fmt.Sprintf("读取脚本: %v", err)
			return writeJSON(*out, result)
		}
		if err := json.Unmarshal(raw, &flow); err != nil {
			result.Status, result.Error = "FAIL", fmt.Sprintf("解析脚本: %v", err)
			return writeJSON(*out, result)
		}
	}

	// 截图能力降级：脚本请求了截图但后端不支持像素时，跳过截图、保留树快照，
	// 并诚实标记 ScreenshotSkipped——不把"跳过"当"截图成功"，也不因此 FAIL。
	// 典型场景：Web/native memDriver 有 DOM 镜像树但无光栅像素。
	wantScreenshot := false
	for _, req := range flow.Snapshots {
		if req.Screenshot {
			wantScreenshot = true
			break
		}
	}
	if wantScreenshot && !caps.Screenshot {
		result.ScreenshotSkipped = true
		result.Note = fmt.Sprintf("后端 %q 不支持像素截图（Screenshot=false），已跳过截图、仅保留结构化树快照", *backend)
	}
	shotOK := func(req bool) bool { return req && caps.Screenshot }

	// @begin 快照（动作前）。
	for _, req := range flow.Snapshots {
		if !strings.HasPrefix(req.Label, "@begin") {
			continue
		}
		snap, err := appDriver.Snapshot(probe.SnapshotOpts{Screenshot: shotOK(req.Screenshot), PNGPath: req.PNGPath, WithTree: req.WithTree})
		if err != nil {
			result.Status, result.Error = "FAIL", fmt.Sprintf("snapshot %s: %v", req.Label, err)
			return writeJSON(*out, result)
		}
		result.Snapshots[req.Label] = snap
	}

	// 交互动作：每条执行后收敛，保证 signal 重渲染完成再断言。
	for i, a := range flow.Actions {
		if err := appDriver.Apply(a); err != nil {
			result.Status = "FAIL"
			result.Steps = append(result.Steps, AppStep{Index: i, Kind: a.Kind, Detail: err.Error()})
			result.Error = fmt.Sprintf("action[%d] %s: %v", i, a.Kind, err)
			return writeJSON(*out, result)
		}
		_ = appDriver.WaitIdle() // 收敛失败不致命，断言会捕获状态
		result.Steps = append(result.Steps, AppStep{Index: i, Kind: a.Kind, Detail: a.NodeID, OK: true})
	}

	// 动作后快照。
	for _, req := range flow.Snapshots {
		if strings.HasPrefix(req.Label, "@begin") {
			continue
		}
		snap, err := appDriver.Snapshot(probe.SnapshotOpts{Screenshot: shotOK(req.Screenshot), PNGPath: req.PNGPath, WithTree: req.WithTree})
		if err != nil {
			result.Status, result.Error = "FAIL", fmt.Sprintf("snapshot %s: %v", req.Label, err)
			return writeJSON(*out, result)
		}
		result.Snapshots[req.Label] = snap
	}

	// 断言：优先取动作后快照（非 @begin），避免 map 无序误取基线（阶段 3 真实 bug：
	// 之前用 lastSnapshotWithTree 遍历 map 随机取，取到 @begin 旧树导致偶发失败）。
	if len(flow.Assertions) > 0 {
		snap := lastActionSnapshot(result.Snapshots)
		if snap == nil {
			result.Status, result.Error = "FAIL", "断言需要至少一张 with_tree=true 的快照"
			return writeJSON(*out, result)
		}
		result.Asserts = probe.AssertAll(snap, flow.Assertions)
		result.AssertsOK, result.AssertsMsg = probe.AssertAllPass(result.Asserts)
		if !result.AssertsOK {
			result.Status = "FAIL"
		}
	}

	return writeJSON(*out, result)
}
