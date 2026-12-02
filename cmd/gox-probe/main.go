// gox-probe：AI UI 探针 CLI。
//
// 让 AI 能"观察"（P0：截图/节点树/布局）和"测试"（P1：点击/输入/滚动/断言/
// Golden Diff）gox UI，覆盖 Skia / Rust / Web 三端，共享统一协议。
//
// 典型用法（声明式脚本，一次进程内完成 observe→interact→assert→diff）：
//
//	gox-probe run -backend skia -script flow.json
//	gox-probe snapshot -backend skia -scene scene.json -png shot.png -out snap.json
//	gox-probe capabilities
//	gox-probe snapshot -backend web-cdp -scene scene.json -png shot.png
//	gox-probe golden -base base.png -cur cur.png -tol 0
//
// 场景 JSON 与 threeway cases.json 的 node 结构一致（kind/text/props/name/children）。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
	"github.com/robertpanvip/gox-core/runtime/probe"
	skprobe "github.com/gox-projects/gox-backend/skia"
	rustprobe "github.com/gox-projects/gox-backend/rust/go"
	webprobe "github.com/gox-projects/gox-backend/web"
	"github.com/robertpanvip/gox-sample/probe/apps"
)

func main() {
	// 阶段 3：注册真实应用（playground/dashboard/filemanager 等）到 probe 全局表。
	if err := apps.RegisterAll(); err != nil {
		fmt.Fprintln(os.Stderr, "注册应用失败:", err)
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	var err error
	switch cmd {
	case "run":
		err = cmdRun(args)
	case "snapshot":
		err = cmdSnapshot(args)
	case "script":
		err = cmdRun(args) // 别名
	case "golden":
		err = cmdGolden(args)
	case "capabilities":
		err = cmdCapabilities(args)
	case "apps":
		err = cmdApps(args)
	case "fuzz":
		err = cmdFuzz(args)
	case "stress":
		err = cmdStress(args)
	case "report":
		err = cmdReport(args)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令 %q\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `gox-probe — AI UI 探针（三端统一）

命令:
  run         执行 JSON 脚本（load→actions→snapshot→assert→golden 全流程）
  apps        列出已注册的真实应用
  apps run    运行真实应用（-app 名称 -script 交互脚本 -backend gpu）
  fuzz run    固定种子随机交互，失败保存可复现现场（阶段 5）
  stress run  长稳/压力测试：资源增长曲线 + 阈值判定（阶段 5）
  report      统一结构化报告导出（summary.json/html + 分用例明细）（阶段 5）
  snapshot    单帧观测：截图 + 结构化节点树 + 布局
  golden      像素 Golden Diff（两张 PNG）
  capabilities 列出三端能力矩阵

全局输入:
  -backend    skia | rust | gpu-native | web | web-cdp（默认 skia）
  -scene      声明式场景 JSON 文件（kind/text/props/name/children）
  -w / -h     视口宽高（CSS 像素）
  -out        结果 JSON 输出路径（默认 stdout）

示例:
  gox-probe capabilities
  gox-probe snapshot -backend skia -scene scene.json -png out.png -out snap.json
  gox-probe run -backend skia -script flow.json
  gox-probe golden -base base.png -cur cur.png`)
}

// newDriver 按后端名创建 adapter。
func newDriver(name string) (probe.Driver, error) {
	switch strings.ToLower(name) {
	case "skia":
		return skprobe.NewProbeDriver(), nil
	case "rust":
		return rustprobe.NewProbeDriver(), nil
	case "gpu", "rust-gpu", "gpu-offscreen":
		return rustprobe.NewGPUProbeDriver(), nil
	case "gpu-native", "native-input", "gpu-offscreen-native":
		// L4：Backend-Integration 级原生输入链路驱动（坐标→Rust命中→InputEvent→Host分发）。
		return rustprobe.NewNativeInputDriver(), nil
	case "web":
		return webprobe.NewProbeDriver(), nil
	case "web-cdp", "cdp", "browser":
		// 浏览器 CDP：真实 Chromium 像素截图 + Input 域原生链路（阶段 9）。
		// 须先编译 wasm（web/e2e/run.sh），运行时 NODE_PATH 含 playwright。
		return webprobe.NewCDPProbeDriver(), nil
	default:
		return nil, fmt.Errorf("未知后端 %q（可选 skia/rust/gpu/gpu-native/web/web-cdp）", name)
	}
}

// loadScene 读取声明式场景 JSON，构建 gxscene.Node 树。
func loadScene(path string) (root *gxscene.Node, width, height int, err error) {
	if path == "" {
		err = fmt.Errorf("缺少 -scene（场景 JSON）")
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		err = fmt.Errorf("读取场景 %s: %w", path, err)
		return
	}
	var s probe.Scene
	if err = json.Unmarshal(raw, &s); err != nil {
		err = fmt.Errorf("解析场景 %s: %w", path, err)
		return
	}
	width, height = 800, 600
	if len(s.Viewport) >= 2 {
		width, height = s.Viewport[0], s.Viewport[1]
	}
	root = probe.BuildScene(s.Root)
	return
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if path == "" {
		fmt.Println(string(data))
		return nil
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}
