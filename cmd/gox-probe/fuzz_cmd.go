package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// cmdFuzz 是阶段 5 的随机交互命令族：
//
//	gox-probe fuzz run -app dashboard -backend gpu -seed 42 -steps 30 \
//	    -report report/ -out result.json
//
// 关键语义：
//   - 开局基于真实应用的初始快照抽取稳定选择器，一次性生成整条动作序列（固定 seed）；
//   - 逐步执行，任一步失败保存现场（seed/动作/失败步/快照/Trace/环境）供精确复现；
//   - seed 相同 → 动作序列相同；失败现场目录按 seed 命名，便于定位重放。
func cmdFuzz(args []string) error {
	if len(args) == 0 || args[0] == "run" && len(args) == 1 {
		return runFuzz(args[1:])
	}
	switch args[0] {
	case "run":
		return runFuzz(args[1:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "用法: gox-probe fuzz run -app NAME -backend gpu -seed N -steps N [-report DIR] [-out result.json]")
		return nil
	default:
		return fmt.Errorf("未知 fuzz 子命令 %q（可用 run）", args[0])
	}
}

// FuzzRunResult 是随机交互会话结果（结构化，AI 可读）。
type FuzzRunResult struct {
	App            string            `json:"app"`
	Backend        string            `json:"backend"`
	Seed           int64             `json:"seed"`
	Steps          int               `json:"steps"`
	Executed       int               `json:"executed"`
	NoOps          int               `json:"no_ops,omitempty"`   // 派发到无 handler 节点的次数（正常 no-op，非缺陷）
	Status         string            `json:"status"`             // PASS | FAIL | UNSUPPORTED
	Artifact       string            `json:"artifact,omitempty"` // 失败现场 manifest 路径
	FailureStep    int               `json:"failure_step,omitempty"`
	Actions        []probe.Action    `json:"actions,omitempty"`
	Screenshot     string            `json:"screenshot,omitempty"`      // 失败时刻真实 PNG（相对现场目录）
	ScreenshotSkip string            `json:"screenshot_skip,omitempty"` // 未截图原因（诚实）
	Env            map[string]string `json:"env,omitempty"`
	Error          string            `json:"error,omitempty"`
}

func runFuzz(args []string) error {
	fs := flag.NewFlagSet("fuzz run", flag.ContinueOnError)
	appName := fs.String("app", "", "已注册真实应用名")
	backend := fs.String("backend", "gpu", "后端：gpu|skia")
	seed := fs.Int64("seed", 42, "固定随机种子")
	steps := fs.Int("steps", 30, "随机动作条数")
	kinds := fs.String("kinds", "", "逗号分隔的动作 kind（默认全集合）")
	reportDir := fs.String("report", "", "失败现场根目录（如 report/fuzz）")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)

	if *appName == "" {
		return fmt.Errorf("fuzz run 需要 -app")
	}
	blueprint, ok := probe.LookupApp(*appName)
	if !ok {
		return fmt.Errorf("应用 %q 未注册", *appName)
	}
	result := &FuzzRunResult{App: *appName, Backend: *backend, Seed: *seed, Steps: *steps, Status: "PASS"}
	if blueprint.UnsupportedReason != "" || blueprint.Kind == "tui" {
		result.Status, result.Error = "UNSUPPORTED", "应用不支持离屏运行: "+blueprint.UnsupportedReason
		return writeJSON(*out, result)
	}

	driver, err := newDriver(*backend)
	if err != nil {
		return err
	}
	defer driver.Close()
	appDriver, ok := driver.(probe.AppDriver)
	if !ok {
		result.Status = "UNSUPPORTED"
		result.Error = fmt.Sprintf("后端 %q 未实现 AppDriver，无法随机交互真实应用", *backend)
		return writeJSON(*out, result)
	}

	mode := probe.RenderModeGPUOffscreen
	if modes := appDriver.Capabilities().RenderModes; len(modes) > 0 {
		mode = modes[0]
	}
	cfg := probe.OffscreenConfig{Mode: mode, Width: blueprint.Width, Height: blueprint.Height, App: blueprint.Name}
	if err := appDriver.LoadApp(blueprint, cfg); err != nil {
		result.Status, result.Error = "FAIL", fmt.Sprintf("LoadApp: %v", err)
		return writeJSON(*out, result)
	}
	if err := appDriver.WaitIdle(); err != nil {
		result.Status, result.Error = "FAIL", fmt.Sprintf("WaitIdle: %v", err)
		return writeJSON(*out, result)
	}

	// 基于初始快照抽取稳定选择器，一次性生成动作序列（可复现的根基）。
	baseSnap, err := appDriver.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		result.Status, result.Error = "FAIL", fmt.Sprintf("初始快照: %v", err)
		return writeJSON(*out, result)
	}
	cands := probe.CandidatesFromTree(baseSnap)
	if len(cands) == 0 {
		result.Status = "UNSUPPORTED"
		result.Error = "初始快照无可交互的稳定选择器，无法生成有意义的随机动作"
		return writeJSON(*out, result)
	}
	fcfg := probe.FuzzConfig{Seed: *seed, Steps: *steps}
	if *kinds != "" {
		for _, k := range strings.Split(*kinds, ",") {
			if k = strings.TrimSpace(k); k != "" {
				fcfg.Kinds = append(fcfg.Kinds, k)
			}
		}
	}
	actions := probe.GenerateSequence(fcfg, cands)
	result.Actions = actions

	artifact := probe.NewFailureArtifact(fcfg, *appName, *backend, actions)
	result.Env = artifact.Env

	// 逐步执行。每一步后 WaitIdle 收敛，保证副作用完成。
	// 随机点到无 handler 的节点（scroll 不可滚动容器、click 无 onClick 元素）是
	// 真实 UI 的正常 no-op，用哨兵错误识别并宽容，不算致命失败；apps run 语义不变。
	for i, a := range actions {
		if err := appDriver.Apply(a); err != nil {
			if errors.Is(err, probe.ErrEventNotConsumed) {
				result.NoOps++
			} else {
				return fuzzFail(result, artifact, i, fmt.Sprintf("action[%d] %s: %v", i, a.Kind, err), appDriver, *reportDir, *out, baseSnap)
			}
		}
		_ = appDriver.WaitIdle()
		result.Executed = i + 1
	}

	// 终态快照：确认应用仍健康（有树、无 error）。
	finalSnap, err := appDriver.Snapshot(probe.SnapshotOpts{WithTree: true})
	if err != nil {
		return fuzzFail(result, artifact, len(actions), fmt.Sprintf("终态快照: %v", err), appDriver, *reportDir, *out, baseSnap)
	}
	if finalSnap.Error != "" {
		return fuzzFail(result, artifact, len(actions), "终态快照报告错误: "+finalSnap.Error, appDriver, *reportDir, *out, finalSnap)
	}
	return writeJSON(*out, result)
}

// fuzzFail 保存失败现场并输出结构化结果。
//
// 失败时刻按顺序做三件事，全部诚实标注、绝不伪造：
//  1. 补拍一张真实离屏 PNG（仅当后端 Capabilities().Screenshot=true）；
//     补拍走与正常 Snapshot 相同的后端路径，因此像素真实、可复现。
//  2. 采集 Trace。
//  3. 写 manifest（截图路径/哈希/跳过原因此时已填好，一并落盘）。
func fuzzFail(result *FuzzRunResult, art *probe.FailureArtifact, step int, errMsg string, d probe.AppDriver, reportDir, out string, snap *probe.Snapshot) error {
	result.Status = "FAIL"
	result.Error = errMsg
	result.FailureStep = step
	art.FailureStep = step
	art.Error = errMsg
	art.Snapshot = snap
	if tr, e := d.Trace(); e == nil {
		art.Trace = tr
	}
	if reportDir != "" {
		dir := probe.FailureArtifactDir(reportDir, art.Seed)
		caps := d.Capabilities()
		// 注入真实截图回调：复用后端 Snapshot(Screenshot:true) 的离屏渲染路径。
		writePNG := func(pngPath string) error {
			s, e := d.Snapshot(probe.SnapshotOpts{Screenshot: true, PNGPath: pngPath, WithTree: false})
			if e != nil {
				return e
			}
			if s == nil || s.PNGPath == "" {
				return fmt.Errorf("后端未返回 PNG 路径")
			}
			return nil
		}
		shot, e := probe.CaptureFailureScreenshot(dir, caps.Screenshot, writePNG)
		switch {
		case e != nil:
			// 截图失败作为局部诊断记入现场，不影响主失败原因。
			art.Skip = fmt.Sprintf("截图导出失败: %v", e)
			result.ScreenshotSkip = art.Skip
		case shot.Skip != "":
			art.Skip = shot.Skip
			result.ScreenshotSkip = shot.Skip
		default:
			art.Screenshot = shot.Path
			art.SHA256 = shot.SHA256
			result.Screenshot = shot.Path
		}
		manifest, e := probe.SaveFailureArtifact(reportDir, art)
		if e != nil {
			result.Error += fmt.Sprintf("（保存现场失败: %v）", e)
		} else {
			result.Artifact = manifest
		}
	}
	return writeJSON(out, result)
}

// collectHeapAlloc 采样当前 Go 进程堆分配（用于压力测试的真实内存样本）。
func collectHeapAlloc() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Alloc
}

// writeResultRaw 供压力测试等命令直接写任意 JSON 对象。
func writeResultRaw(path string, v any) error {
	_, err := json.Marshal(v) // 提前触发序列化错误
	if err != nil {
		return err
	}
	return writeJSON(path, v)
}
