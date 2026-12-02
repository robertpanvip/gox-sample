package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// cmdStress 是阶段 5 的长稳/压力测试命令：
//
//	gox-probe stress run -app dashboard -backend gpu -rounds 30 \
//	    -actions-per-round 5 -min-samples 10 -out result.json
//
// 每轮：执行若干真实动作 → WaitIdle → 采样 Resources() + 进程堆。
// 结论由 probe.AnalyzeStress 给出，数据不可用时诚实 UNSUPPORTED，
// 样本不足 NOT_RUN，超阈值 FAIL——绝不把"没数据"当"无泄漏"。
func cmdStress(args []string) error {
	if len(args) == 0 || args[0] == "run" && len(args) == 1 {
		return runStress(args[1:])
	}
	switch args[0] {
	case "run":
		return runStress(args[1:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "用法: gox-probe stress run -app NAME -backend gpu -rounds N [-actions-per-round N] [-out result.json]")
		return nil
	default:
		return fmt.Errorf("未知 stress 子命令 %q（可用 run）", args[0])
	}
}

type StressRunResult struct {
	App         string                 `json:"app"`
	Backend     string                 `json:"backend"`
	Rounds      int                    `json:"rounds"`
	Samples     []probe.ResourceSample `json:"samples,omitempty"`
	Verdict     *probe.StressVerdict   `json:"verdict"`
	Status      string                 `json:"status"`
	Error       string                 `json:"error,omitempty"`
}

func runStress(args []string) error {
	fs := flag.NewFlagSet("stress run", flag.ContinueOnError)
	appName := fs.String("app", "", "已注册真实应用名")
	backend := fs.String("backend", "gpu", "后端：gpu|skia")
	rounds := fs.Int("rounds", 30, "采样轮数")
	actionsPerRound := fs.Int("actions-per-round", 3, "每轮执行的随机动作数")
	seed := fs.Int64("seed", 2026, "动作随机种子")
	minSamples := fs.Int("min-samples", 10, "采样点下限")
	maxHeapGrowth := fs.Float64("max-heap-growth", 2.0, "堆增长倍数阈值")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)

	if *appName == "" {
		return fmt.Errorf("stress run 需要 -app")
	}
	blueprint, ok := probe.LookupApp(*appName)
	if !ok {
		return fmt.Errorf("应用 %q 未注册", *appName)
	}
	result := &StressRunResult{App: *appName, Backend: *backend, Rounds: *rounds}
	if blueprint.UnsupportedReason != "" || blueprint.Kind == "tui" {
		result.Status = "UNSUPPORTED"
		result.Error = "应用不支持离屏运行: " + blueprint.UnsupportedReason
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
		result.Error = fmt.Sprintf("后端 %q 未实现 AppDriver，无法长稳测试", *backend)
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

	// 生成一轮复用动作序列（固定 seed + 初始树稳定选择器）。
	baseSnap, _ := appDriver.Snapshot(probe.SnapshotOpts{WithTree: true})
	cands := probe.CandidatesFromTree(baseSnap)
	fcfg := probe.FuzzConfig{Seed: *seed, Steps: *actionsPerRound}
	actions := probe.GenerateSequence(fcfg, cands)

	for round := 0; round < *rounds; round++ {
		for _, a := range actions {
			if err := appDriver.Apply(a); err != nil && !errors.Is(err, probe.ErrEventNotConsumed) {
				result.Status, result.Error = "FAIL", fmt.Sprintf("round %d action %s: %v", round, a.Kind, err)
				return writeJSON(*out, result)
			}
			// 未消费事件是正常 no-op，不阻断压力循环。
		}
		_ = appDriver.WaitIdle()
		var stats *probe.ResourceStats
		if s, e := appDriver.Resources(); e == nil {
			stats = s
		}
		result.Samples = append(result.Samples, probe.ResourceSample{
			Iteration: round, Stats: stats, HeapAllocBytes: collectHeapAlloc(),
		})
	}

	v := probe.AnalyzeStress(result.Samples, probe.StressConfig{
		MinSamples: *minSamples, MaxHeapGrowth: *maxHeapGrowth,
	})
	result.Verdict = v
	result.Status = string(v.Status)
	return writeJSON(*out, result)
}
