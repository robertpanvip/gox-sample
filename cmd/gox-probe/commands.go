package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// Flow 是 run 子命令的声明式脚本：一次进程内完成观察→交互→断言→diff。
type Flow struct {
	Backend    string            `json:"backend"`
	Scene      probe.Scene       `json:"scene"`
	Actions    []probe.Action    `json:"actions"`
	Snapshots  []SnapshotRequest `json:"snapshots"`
	Assertions []probe.Assertion `json:"assertions"`
	Golden     *GoldenRequest    `json:"golden"`
}

type SnapshotRequest struct {
	Label   string `json:"label"`
	Screenshot bool `json:"screenshot"`
	PNGPath string `json:"png_path"`
	WithTree bool   `json:"with_tree"`
}

type GoldenRequest struct {
	Kind      string  `json:"kind"`       // pixels | tree
	Base      string  `json:"base"`       // 基线路径（PNG 或 snapshot JSON）
	Tol       float64 `json:"tol"`
}

// FlowResult 是脚本执行结果（结构化，AI 可读）。
type FlowResult struct {
	Backend    string                  `json:"backend"`
	Capabilities probe.Capabilities    `json:"capabilities"`
	Snapshots  map[string]*probe.Snapshot `json:"snapshots,omitempty"`
	Asserts    []probe.AssertResult     `json:"asserts,omitempty"`
	AssertsOK  bool                     `json:"asserts_ok"`
	AssertsMsg string                   `json:"asserts_msg,omitempty"`
	Golden     *probe.DiffResult        `json:"golden,omitempty"`
	Error      string                   `json:"error,omitempty"`
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	script := fs.String("script", "", "JSON 脚本路径")
	backend := fs.String("backend", "skia", "skia|rust|web")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)

	if *script == "" {
		return fmt.Errorf("缺少 -script")
	}
	raw, err := os.ReadFile(*script)
	if err != nil {
		return fmt.Errorf("读取脚本 %s: %w", *script, err)
	}
	var flow Flow
	if err := json.Unmarshal(raw, &flow); err != nil {
		return fmt.Errorf("解析脚本 %s: %w", *script, err)
	}
	if flow.Backend != "" {
		*backend = flow.Backend
	}

	driver, err := newDriver(*backend)
	if err != nil {
		return err
	}
	defer driver.Close()

	result := &FlowResult{Backend: *backend, Capabilities: driver.Capabilities(), Snapshots: map[string]*probe.Snapshot{}, AssertsOK: true}
	w, h := 800, 600
	if len(flow.Scene.Viewport) >= 2 {
		w, h = flow.Scene.Viewport[0], flow.Scene.Viewport[1]
	}
	root := probe.BuildScene(flow.Scene.Root)
	if err := driver.Load(root, w, h); err != nil {
		result.Error = err.Error()
		writeJSON(*out, result)
		return err
	}

	// 快照采集点：脚本可在 actions 之前先取基线。
	// 约定 snapshots[].label 以 "@begin" 开头表示动作前采集，否则动作后采集。
	for _, req := range flow.Snapshots {
		if len(req.Label) < 6 || req.Label[:6] != "@begin" {
			continue
		}
		snap, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: req.Screenshot, PNGPath: req.PNGPath, WithTree: req.WithTree})
		if err != nil {
			result.Error = fmt.Sprintf("snapshot %s: %v", req.Label, err)
			writeJSON(*out, result)
			return err
		}
		result.Snapshots[req.Label] = snap
	}

	// 交互动作
	for i, a := range flow.Actions {
		if err := driver.Apply(a); err != nil {
			result.Error = fmt.Sprintf("action[%d] %s: %v", i, a.Kind, err)
			writeJSON(*out, result)
			return err
		}
	}

	// 动作后快照
	for _, req := range flow.Snapshots {
		if len(req.Label) >= 6 && req.Label[:6] == "@begin" {
			continue
		}
		snap, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: req.Screenshot, PNGPath: req.PNGPath, WithTree: req.WithTree})
		if err != nil {
			result.Error = fmt.Sprintf("snapshot %s: %v", req.Label, err)
			writeJSON(*out, result)
			return err
		}
		result.Snapshots[req.Label] = snap
	}

	// 断言：用最近一张含树的 snapshot
	snapForAssert := lastSnapshotWithTree(result.Snapshots)
	if snapForAssert != nil {
		result.Asserts = probe.AssertAll(snapForAssert, flow.Assertions)
		result.AssertsOK, result.AssertsMsg = probe.AssertAllPass(result.Asserts)
	} else if len(flow.Assertions) > 0 {
		result.Error = "断言需要至少一张 with_tree=true 的 snapshot"
		writeJSON(*out, result)
		return fmt.Errorf("%s", result.Error)
	}

	// Golden diff（脚本内）：pixels 用两张截图路径；tree 用 @begin 与动作后快照
	if flow.Golden != nil {
		g := flow.Golden
		switch g.Kind {
		case "pixels":
			// 取两张 labeled snapshot 的 PNGPath
			var basePNG, curPNG string
			for label, snap := range result.Snapshots {
				if snap.PNGPath == "" {
					continue
				}
				if label == g.Base {
					basePNG = snap.PNGPath
				} else if curPNG == "" {
					curPNG = snap.PNGPath
				}
			}
			if basePNG == "" || curPNG == "" {
				result.Error = "golden pixels 需要 base 标签对应一张截图 + 另一张截图"
			} else {
				result.Golden = gp(basePNG, curPNG, g.Tol)
			}
		case "tree":
			var baseSnap, curSnap *probe.Snapshot
			for label, snap := range result.Snapshots {
				if label == g.Base {
					baseSnap = snap
				} else if !strings.HasPrefix(label, "@begin") && curSnap == nil {
					curSnap = snap
				}
			}
			if baseSnap == nil || curSnap == nil {
				result.Error = "golden tree 需要 @begin 基线快照 + 动作后快照"
			} else {
				d := probe.DiffTree(baseSnap, curSnap, g.Tol)
				result.Golden = &d
			}
		default:
			result.Error = fmt.Sprintf("未知 golden kind %q", g.Kind)
		}
	}

	return writeJSON(*out, result)
}

func gp(base, cur string, tol float64) *probe.DiffResult {
	d := probe.DiffPixels(base, cur, tol, 20)
	return &d
}

func lastSnapshotWithTree(m map[string]*probe.Snapshot) *probe.Snapshot {
	var best *probe.Snapshot
	for _, snap := range m {
		if len(snap.Tree) > 0 {
			best = snap // map 无序，取任一含树的；多快照场景用 label 约定
		}
	}
	return best
}

func cmdSnapshot(args []string) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	backend := fs.String("backend", "skia", "skia|rust|web")
	scene := fs.String("scene", "", "场景 JSON")
	png := fs.String("png", "", "截图输出路径")
	out := fs.String("out", "", "结果 JSON 输出路径")
	w := fs.Int("w", 800, "视口宽")
	h := fs.Int("h", 600, "视口高")
	noTree := fs.Bool("no-tree", false, "不导出节点树")
	fs.Parse(args)

	driver, err := newDriver(*backend)
	if err != nil {
		return err
	}
	defer driver.Close()
	root, sw, sh, err := loadScene(*scene)
	if err != nil {
		return err
	}
	if *w != 800 {
		sw = *w
	}
	if *h != 600 {
		sh = *h
	}
	if err := driver.Load(root, sw, sh); err != nil {
		return err
	}
	snap, err := driver.Snapshot(probe.SnapshotOpts{Screenshot: *png != "", PNGPath: *png, WithTree: !*noTree})
	if err != nil {
		return err
	}
	return writeJSON(*out, snap)
}

func cmdGolden(args []string) error {
	fs := flag.NewFlagSet("golden", flag.ContinueOnError)
	base := fs.String("base", "", "基线 PNG")
	cur := fs.String("cur", "", "实拍 PNG")
	tol := fs.Float64("tol", 0, "单通道容差")
	out := fs.String("out", "", "结果 JSON 输出路径")
	fs.Parse(args)
	if *base == "" || *cur == "" {
		return fmt.Errorf("golden 需要 -base 和 -cur")
	}
	d := probe.DiffPixels(*base, *cur, *tol, 50)
	return writeJSON(*out, &d)
}

func cmdCapabilities(args []string) error {
	type row struct {
		probe.Capabilities
	}
	rows := []probe.Capabilities{}
	for _, name := range []string{"skia", "rust", "gpu-native", "web", "web-cdp"} {
		d, err := newDriver(name)
		if err != nil {
			return err
		}
		rows = append(rows, d.Capabilities())
		d.Close()
	}
	return writeJSON("", rows)
}
