# gox-sample — GoX 命令行工具与平台示例

本仓是 GoX 三仓布局中的**工具与示例仓**：命令行工具（`gox-tui` / `gox-idea` / `gox-term`）和依赖真实后端的平台示例（桌面 Rust/wgpu、Web/wasm、Android、路由器等）。生产桌面与 probe/离屏回归统一走 Rust/wgpu 单轨（无硬件 GPU 时 llvmpipe 软件模拟）。

语言语法、编译器、LSP、运行时（scene / app / signal / list / router）与预制控件库都在 **[gox-core](https://github.com/robertpanvip/gox-core)** 仓，渲染后端（Skia / Rust / Web / GPU）在 **[gox-backend](https://github.com/gox-projects/gox-backend)** 仓。本仓**不含**这些核心代码，请勿在本仓查找 `runtime/` / `pkg/` / `internal/` / `docs/`——它们不存在。

> 想学 **GX 语言与响应式 API**（`pub` / `enum` / `sig` / JSX / 组件 Props / 类型检查等），请读 [gox-core README](https://github.com/robertpanvip/gox-core#readme) 与 [gox-core 文档目录](https://github.com/robertpanvip/gox-core/tree/main/docs)：[语言规范](https://github.com/robertpanvip/gox-core/blob/main/docs/language-spec.md) · [架构](https://github.com/robertpanvip/gox-core/blob/main/docs/architecture.md) · [路由与转场](https://github.com/robertpanvip/gox-core/blob/main/docs/ROUTER.md) · [样式与全量事件](https://github.com/robertpanvip/gox-core/blob/main/docs/STYLE.md)。

## 三仓布局

三仓需相邻放置（同一父目录下），`go.mod` / `go.work` 用相对路径 `replace` 互相引用：

```
<parent>/
├── gox-core/      编译器、LSP、运行时、组件库、纯语言 .gx 示例与文档
├── gox-backend/   Rust / Skia / Web / GPU 后端实现与 Skia 绑定
└── gox-sample/    本仓：命令行工具 + 依赖后端的平台示例
```

后端只依赖 `gox-core` 的 `app.Backend` 契约，`go list -deps` 确认 core 对后端零编译依赖。本仓的示例通过 `replace ... => ../gox-core` / `../gox-backend/...` 引用相邻两仓。

## GX 源码与编译产物

本仓**只入库 GX 源码（`.gx`）**。由 `.gx` 转译生成的同名 `.go`（如 `ui/app.go`、`rn-ports/todo/view.go`）**不入库**，已在 `.gitignore` 中列出。因此全新 clone 后源码树里没有这些产物，直接 `go build` / `go test` 会因缺少产物符号而失败。

构建前先重建产物（需要相邻的 `gox-core` 仓）：

```bash
bash scripts/rebuild_generated.sh
```

该脚本从 `../gox-core` 构建 gox 编译器，把 `.gitignore` 列出的每个 `.gx` 转译回源码树原位，生成的文件被 gitignore 忽略、不会污染工作区。CI 的 test / build job 已内置这一步。若已有 gox 二进制，可用 `GOX_BIN=/path/to/gox bash scripts/rebuild_generated.sh` 跳过编译。

日常改 GX 逻辑时**只改 `.gx`**，再跑重建脚本刷新产物；不要直接改产物 `.go`（下次重建会被覆盖）。

## 目录结构

```
gox-sample/
├── cmd/                 命令行工具（各自独立 module）
│   ├── gox-tui/         TUI（module github.com/robertpanvip/gox-tui）
│   ├── gox-idea/        IDEA 配套 UI（module github.com/robertpanvip/gox-idea）
│   └── gox-term/        终端（module github.com/robertpanvip/gox-term）
├── examples/            平台示例（依赖 gox-backend；各自可独立 module）
└── scripts/             构建 / 浏览器 E2E / TUI 录制等校验脚本
```

## 构建与测试

需 Go 1.27+（Rust 后端示例另需 Rust toolchain 与相邻两仓）。本仓顶层 module 只作 `go.work` 容器、无 Go 包，测试按子模块逐个跑：

```bash
make build          # 构建 gox-tui / gox-idea / gox-term
make test           # 逐个工具模块运行 go test ./...（后端测试在 gox-backend 仓）
make clean          # 清理构建产物
```

`gox` 编译器 CLI（`gox build` / `gox fmt` / `gox lsp` / `gox init` / `gox run` 等）在 **gox-core** 仓，安装方式见 [gox-core README 快速开始](https://github.com/robertpanvip/gox-core#快速开始)。

## 平台示例

`examples/` 下的示例依赖 gox-backend 的真实渲染后端；纯语言 `.gx` 示例在 gox-core 仓的 `examples/`。主要示例：

| 示例 | 说明 |
|---|---|
| `desktop-demo` | GX → Rust/wgpu 真实桌面窗口，用 gox-core 预制 `widgets` 控件的可输入看板 |
| `kanban` | GX → Rust/wgpu 看板桌面应用（多看板/搜索/主题/增删改 + 原生拖拽 dataTransfer），参考 Kanri clean-room 重写 |
| `widget-showcase` / `web-widget-showcase` | Apple macOS 风格组件库的可视化验证（桌面 / Web-wasm） |
| `icon-gallery` | 具名矢量图标组件集 showcase |
| `skia-gallery` / `skia-style-demo` / `skia-overlay-demo` | 组件画廊、高级样式（absolute/shadow/虚拟滚动/transition）、浮层命中验证（V2 Rust 后端） |
| `wasm-demo` | GX 应用 + Web 后端一起编译为 wasm 在浏览器运行 |
| `router-desktop` | 真实桌面窗口里跑 `gxrouter` 转场动画（手动 FrameScheduler 控制时序） |
| `fetch-demo` | 网络请求示例 |
| `fpsbench` | 高刷帧率实测工具 |
| `playground` | 「用 GX 写 GX」自举 playground（桌面 Rust/wgpu+winit / 网页 web+wasm 共用场景树；单文件 `web/playground.html` 内联 wasm 可直接双击打开） |
| `rn-ports` | React Native 应用移植集（井字棋 / 计算器 / 列表等，对照测试） |

各示例多为独立 module，进入目录后按其 `README.md`（若有）或 `go.mod` 运行。预制控件库 `widgets` 的 import 路径是 `github.com/robertpanvip/gox-core/widgets`，不是后端仓路径。

## Web Playground

`examples/playground/web/playground.html` 内联了 wasm（gzip+base64）与全部前端代码，`file://` 直接打开即可，无需服务器；内置的 GX 编译器 + 符号表提供浏览器本地实时诊断与 LSP 能力。构建脚本在 `examples/playground/web/build.sh`。
