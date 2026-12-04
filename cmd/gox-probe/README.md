# gox-probe — AI UI 探针 & GX Offscreen 运行能力

让 AI 能**观察**（P0）、**测试**（P1）并在**无显示器环境运行**（Offscreen）真实 GX 应用。要区分两层能力：

- **协议/声明式场景探针**：`Driver` 协议三端通用——Skia（CPU 光栅）、Rust（结构镜像）、Web（DOM 镜像），`gox-probe snapshot/run -backend skia|rust|web` 均可用。
- **生产与真实 app 自动化回归**：统一走 **Rust/wgpu 单轨**（无硬件 GPU 时用 Mesa llvmpipe 软件模拟，同一套 WGSL 管线软件执行）。生产桌面 app 本就只用 `app.Use(rb.NewBackend())`，自动化回归复用同一路径，只维护一套渲染后端。

设计原则：**先做观察/测试/离屏运行的硬能力，不做 AI 视觉评判**。视觉评判必须建立在结构化 Snapshot 之上，是更上层的事；本工具只产出可 JSON 序列化的观测/断言/diff/Trace 结果。

## 术语：Headless ≠ Offscreen

| 术语 | 含义 | GX 支持 |
|---|---|---|
| **Headless** | 不依赖真实显示器与桌面交互环境运行；进程里没有窗口系统 | ✅ |
| **Offscreen** | 不把内容呈现到真实屏幕，但执行**完整布局+绘制**并可读取结果（像素/树/Trace） | ✅ Rust/wgpu（llvmpipe 软件模拟） |

GX 优先建设**无窗口 Offscreen**。两者都必须复用真实 Backend 的窗口/Surface/布局/绘制架构，禁止另写一套 Layout 或 Mock Renderer，禁止绕过组件生命周期与响应式调度。

## Offscreen 模式：GPU 单轨

| 模式 | 实现 | readback | 用途 |
|---|---|---|---|
| **GPU Offscreen** (`gpu-offscreen`) | wgpu + WGSL 真实管线，渲染到离屏 texture，`copy_texture_to_buffer` 回读；无硬件 GPU 时由 Mesa llvmpipe 软件模拟 | ✅ 离屏 readback | 生产与自动化测试的唯一路径：真实 GPU 绘制链路 + 布局 + 像素 Golden |

> **架构收敛**：不再维护 Skia CPU 光栅这套"第二渲染后端"。历史上 CPU 与 GPU 双轨并用（见文末"全量单轨到 GPU 离屏"），当时曾靠 `Capabilities.RenderModes` 分别声明、分别跑来防止"CPU 通过不代表 GPU 正确"。现在生产与回归已统一到 GPU 单轨，软件执行由 llvmpipe 承担，**同一套 WGSL 管线**；GPU 驱动在无 adapter 时仍明确报错（错误码 2），**不静默回退 CPU**。Skia 仅在 `threeway-parity.sh` 中作为样式语义交叉校验保留，不是第二套生产/回归后端。

## 阶段与状态

| 阶段 | 能力 | 状态 |
|---|---|---|
| **P0 Offscreen** | 真实 app 无显示器运行、固定时钟/DPI/尺寸、GPU 单轨（llvmpipe 软件模拟） | ✅ |
| **P0 UI Inspect + Trace** | 截图、结构化节点树、布局、Render Trace、资源状态 | ✅ |
| **P1 自动化交互 + 视觉回归** | 点击/输入/滚动/按键/Resize/WaitIdle、断言、Golden Diff | ✅ |
| **P1 真实应用回归** | desktop-demo / gox-idea 均 GPU 单轨跑通 | ✅ |
| **P2 CI/报告/压力/随机** | CI 编排、失败报告（本轮骨架）、压力与随机测试（后续） | ⚠️ 骨架 |

## 三端能力矩阵（诚实声明）

`gox-probe capabilities` 实时输出。`Capabilities` 中 `offscreen/headless/app_loading/readback/render_modes/unsupported` 明确 abilities 边界：

| 后端 | 截图 | 树/布局 | 事件 | 角色 | 说明 |
|---|---|---|---|---|---|
| **rust-gpu-offscreen** | ✅ | ✅ | ✅* | **生产 + 自动化回归单轨** | 真实 wgpu 离屏渲染+readback（llvmpipe 软件模拟）；无 adapter 报错不回退；*事件在 Go 侧按场景树派发 |
| **skia** | ✅ | ✅ | ✅ | 声明式场景探针 / 语义交叉校验 | CPU 离屏光栅；仅 `gox-probe snapshot/run` 与 `threeway-parity.sh` 使用，**不再跑真实 app 回归** |
| **rust** | ❌ | ✅ | ✅ | 结构观测 | 真实 frame mirror 接收；生产路径无 readback（生产 desktop 已切 `rust-gpu-offscreen`） |
| **web** | ❌ | ✅ | ✅ | 浏览器目标 | native memDriver 的 DOM 镜像；像素截图需浏览器 CDP |

## CLI 命令

```sh
go run ./cmd/gox-probe capabilities

# P0 单帧观测（声明式场景探针，可选 skia|rust|web）
go run ./cmd/gox-probe snapshot -backend skia -scene scene.json -png shot.png -out snap.json

# P1 声明式脚本：load → [actions] → snapshots → assertions → golden
go run ./cmd/gox-probe run -backend skia -script flow.json -out result.json

# Golden 像素 diff
go run ./cmd/gox-probe golden -base base.png -cur cur.png -tol 0
```

> 上述 `snapshot/run` 走**声明式场景探针**（三端通用，用于协议/能力校验）。真实 app 的自动化回归请走下一节的 `-offscreen`（GPU 单轨），二者分工不同。

## 真实应用 Offscreen 运行（核心）

真实 app **自带** `-offscreen` 模式，复用自己的 build 函数，走完整 `app.OpenWith → app.Render` 生命周期（组件副作用、signal/effect、响应式接线全部发生，`OpenWith` 为探针内部使用的遗留装配入口，业务代码推荐用 `app.use`），不是另写的测试组件：

```sh
# desktop-demo（PULSE 看板）：GPU 单轨（llvmpipe 软件模拟）
go run ./examples/desktop-demo -offscreen -out ./_offscreen

# gox-idea（WebStorm 风格 IDE）：同样 GPU 单轨
go run ./cmd/gox-idea -offscreen -out ./_offscreen
```

`-offscreen` 固定走 GPU；旧的 `-gpu` flag 与 Skia CPU 分支已移除（无需再选模式）。产物：`<app>-gpu.png` + `<app>-gpu.json`（截图 + 节点树 + 布局 + Render Trace + 资源状态）。固定时钟 `FixedClockUnixNano` 与 DPR=1，保证跨次可重复。

### 真实应用 Offscreen 覆盖矩阵

| 应用 | 类型 | GPU Offscreen（单轨） | 备注 |
|---|---|---|---|
| **desktop-demo** (PULSE) | GX 场景树 | ✅ 完整（文字/卡片/进度条/按钮） | 复用同一 build，最易跑通 |
| **gox-idea** (IDE) | GX 场景树 | ✅ 完整（三区布局 + 语法高亮代码 + 文件名 + 状态栏） | 详见下方 |
| **gox-term** | bubbletea 终端 TUI | ❌ 明确排除 | 见下节 |

### 真实 app 的 probe 断言套件（自动抓缺陷，不只看 PNG）

`cmd/gox-idea/offscreen_probe_test.go` 用 `probe.AppDriver` 加载**真实** `ui.Playground()`，
把回归从「截图文件存在」升级为「结构化断言真正通过」。这组测试让 AI/CI 无需人参与即可验证渲染正确性：

| 用例 | 抓什么缺陷 | 关键手段 |
|---|---|---|
| `TestIdeaOffscreen_RealAppAssertions` | 文字丢失、节点缺失、布局崩溃、未走真实绘制链 | GPU 离屏文本锚点断言 + 非零 rect 计数 + Trace `text/rich-text` 指令数 + 资源帧数 |
| `TestIdeaOffscreen_DeterministicGolden` | 非确定性渲染 | 固定时钟下两次独立会话：节点树 `DiffTreeByOrder` + 截图像素 `DiffPixels`(tol=0) |
| `TestPulseOffscreenGPU_RealAppAssertions` | GPU 截图缺字/节点缺失（曾出现的真实缺陷） | GPU 模式文本锚点 + 截图哈希；无 adapter 明确 skip 不回退 |
| `TestPulseOffscreenGPU_DeterministicGolden` | PULSE 交互终态非确定性 | GPU 固定时钟 Golden |

**严格交互因果断言**（`examples/desktop-demo/interaction_probe_test.go`，PULSE 看板）：
不满足于「点完没崩」，而是用 `probe.AssertTextAt` 锁定**跨区域因果**——点击左下的按钮，
上方对应数值必须精确变成推导值，无关区域必须保持不变：

| 用例 | 验证的因果 |
|---|---|
| `TestPulseInteractionBoostAndReset` | 点 `+BOOST` → REQUESTS 42→52、THROUGHPUT 84→104、LOAD 84%→4%、UPTIME 不变；点 `-RESET` → 全部精确回滚 |
| `TestPulseInteractionClear` | 点 `CLEAR` → 输入框变 placeholder、问候语 `operator` 消失、数值卡片不受影响 |
| `TestPulseInteractionIsDeterministic` | 同一交互序列跑两次，终态截图逐像素一致（交互也确定，不只是首屏） |

位置化断言用 `probe.AssertTextAt(snap, x, y, want)`：在无稳定名称的真实 UI 上，
「某坐标区域的文本精确等于 X」就是可靠判据——这正是「左边点了、右边应该是什么样」的可执行表达。

**IDE 的交互因果**（`cmd/gox-idea/interaction_probe_test.go`）：
- `TestIdeaInteractionOpenFileTab`：点左侧项目树的 `02_counter.gx` → 顶部标签栏必须精确出现
  `02 Counter.gx`，且原 `01 Hello GX.gx` 标签不受影响；
- `TestIdeaInteractionOpenFileTabDeterministic`：连续点两个文件，终态节点树可重复。
  Golden 只忽略 `gx-anchor-id`（运行时 popover 计数器），`color` 等其余 props 严格比对。
- `TestIdeaInteractionScrollSwitchScroll`：**代码区滚动 → 点左边项目树切换文件 → 再次滚动**的
  严格回归（用户报的易错序列）。三跳都同时断言内部受控值 `DebugScrollTop()` 与视觉行号
  (`AssertTextAt` 锁定 gutter 区)：滚动后 scrollTop>0 且行号离开 1；切换后必须归零且行号回 1
  （目标预置为长文档，避免 `maxScroll=0` 夹紧掩盖缺陷）；再滚动重新生效。能自动抓住
  「打开文件沿用旧滚动位置」「切换后视图没回顶部」这类缺陷。
  有效性经缺陷注入验证：移除 `SetText/Home` 归零且禁用光标跟随回滚后，该断言确实变红
  （说明归零由「显式归零 + 光标跟随 effect」两道保险共同保证）。

**剧本式多步场景**（`cmd/gox-idea/scenario_probe_test.go`，`TestScenarioCodeScroll`）：
按「正常操作流程」编写，把【每一步操作】和【这步后页面应出现的结构】都写进用例，
组合成一条完整操作流（初始 → 设长文档 → 滚10行 → 再滚40行 → 滚动中切到另一个长文档
→ 再滚 → 滚回顶）。页面结构从真实快照提取并逐步断言：gutter 精确行号序列、状态栏行数、
面包屑、标签、内部 scrollTop。任何一步不符即失败。重点覆盖滚动，尤其「滚动中切换」（步骤5）：
目标特意用长文档避免短文档 `maxScroll=0` 夹紧掩盖缺陷。两轮缺陷注入均被抓出——
破坏滚动归零 → 步骤5 scrollTop 残留 1100；状态栏改回静态值 → 步骤2-7 全是陈旧行数。

跨两个 app 的交互断言都遵循同一原则：**只验因果与内容，不被无关 UI 状态误伤，
但也不把真实缺陷当"无关状态"忽略掉**。下面就是一个反例——严格断言抓出的真实 bug：

> **标签激活高亮不跟随（已修复）**：`TestIdeaInteractionOpenFileTabDeterministic` 最初失败于
> `color` 跨会话漂移（`#f5f5f7` vs `#a1a1a6`）。定位到 `ui.tabItem` 把 `act/tone/bg`
> 在 build 时静态求值：`SwitchTab` 只改 `activeTabName` signal、`tabs` 列表不变时
> `For` 不重建 item，高亮就停在 build 那一刻——表现为「点了别的标签，旧标签仍亮着」。
> 修复为把 `tone/bg` 做成响应式 getter（随 `activeTabName` 更新）。缺陷注入验证过：
> 把修复临时回退成静态求值，激活色断言与确定性断言都会失败。
>
> 教训：`gx-anchor-id` 这类运行时计数器可以正当地从 Golden 忽略；但 `color` 反映的是
> 真实渲染状态，跨会话不一致必须先查根因，绝不能一键忽略了事。

> **状态栏/面包屑行数陈旧（已修复）**：`TestScenarioCodeScroll` 步骤2 期望状态栏从
> `11 lines` 变成 `124 lines`，实测不变。根因：`widgets.Text` 的 `value` 经 `scene.Get`
> 读取，而 `Prop` 只认 `func() any` 为响应式 getter；`app.go` 里 `EditorStatus()`、
> `breadcrumbText()`、`terminalLines()` 等传的是**静态 string**（build 时求值一次即固定），
> 所以设长文档、切换文件后这些文本永远停在初始值。改为 `func() any { return ... }` 包裹后，
> 状态栏/面包屑/终端行数都随真实 state 更新。缺陷注入验证过：改回静态值，剧本步骤2-7 全红。

要点：
- **真实 app 树无稳定身份**（无 gx-name、节点 ID 全局递增、`gx-anchor-id` 是运行时 popover 计数器），
  故 Golden 用 `DiffTreeByOrder` 按 DFS 顺序对齐比较 kind/text/rect/props，并显式忽略 `gx-anchor-id`；
  声明式 UI 仍用按身份匹配的 `DiffTree`，两者并存、互不破坏。
- 断言有效性由 `gox-core/runtime/probe/defect_injection_test.go` 反向证明：注入丢字/节点缺失/布局崩溃
  三类缺陷，断言必须全部失败——防止回归套件退化成橡皮图章。
- 回归入口 `scripts/offscreen-regression.sh` 已把该断言套件作为**核心判据**，截图产物仅作人工查看补充。

```bash
# 只跑 probe 断言套件
XDG_RUNTIME_DIR=/tmp/runtime-root go test ./cmd/gox-idea/ -run TestIdeaOffscreen -v
# 完整离屏回归（断言套件 + 三模式截图 + JSON 报告）
XDG_RUNTIME_DIR=/tmp/runtime-root ./scripts/offscreen-regression.sh
```

## gox-term 为何明确排除（不强行移植）

`gox-term` 是 **bubbletea 终端 TUI**（`tea.NewProgram(...).Run()`）：渲染到 TTY 字符终端，**不产生任何 `scene.Node` 场景树**，不经过 GX 的 Layout 与 Backend 绘制。

本工具的核心约束是"必须走真实 GX 布局和绘制、不能另写模拟后端"。对 gox-term 这条**物理上不成立**——它没有 GX 绘制链路可复用。因此：

- 诚实标注为不可 Offscreen（blueprint `Kind:"tui"`，`UnsupportedReason` 说明原因），加载时明确拒绝；
- 保留其真实终端行为测试（终端输入/PTY/字符输出），与 GX Offscreen 体系解耦；
- 若未来要把 gox-term 纳入 GX Offscreen，需先把它**移植成 GX 应用**（另立项目），不属于本基础设施范畴。

`probe.LoadApp` 对 `Kind:"tui"` 或带 `UnsupportedReason` 的 blueprint 直接返回错误，不会静默产出假结果。

## GPU 离屏文本链路（已修复的两个根因）

早期 gox-idea GPU 离屏截图只有框架、没有文字。逐步定位出两个独立 bug，均已修复：

1. **漏掉 glyphon 文本 pass**：初版 `gx_offscreen_render_scene` 另建独立 `gx_gpu::Offscreen`（自己的 device）只画 `GpuFrame` 形状，而 glyphon 的 atlas/text_renderer 属于 `Renderer` 的 device，跨 device 无法共享。修复为 `Renderer::render_offscreen_rgba()`——复用自身 device/queue/gpu/atlas/text_renderer，在同一个 render pass 里画完形状 + 文本再回读（`render_now` 同源）。
2. **TextBounds 坐标系错误**：`build_text_areas` 把 glyphon 0.9 的 `TextBounds` 写成相对 `left/top` 的偏移，而 glyphon 契约是**绝对屏幕坐标**（`physical_glyph.x/y` 已含 left/top，`prepare` 用 `x > bounds_max` 直接剔除）。结果 overflow 容器内文本（文件名/编辑器代码/路径）bounds 数值很小、被全部剔除，只剩全屏 clip 的菜单文字。修复为绝对坐标 + 视口宽高参数。

修复后 GPU 离屏截图分区文字覆盖率达标（菜单 0.94、标签 0.93、文件树 0.87、编辑器 1.20），gox-idea 三区布局 + 语法高亮代码 + 文件名 + 状态栏完整。这两个 bug 是双后端 era 用像素级离屏比对抓出来的；如今回归单轨走 GPU，同类问题由 `TestIdeaOffscreen_RealAppAssertions` 的文本锚点断言持续守护。

## 浮层（Popover）"点击 ↔ 弹出位置"严格剧本测试

`cmd/gox-idea/popover_probe_test.go::TestPopoverPosition` 按正常操作流程逐步验证菜单浮层定位，
把**每一步操作**与**这一步页面应出现的结构**写进用例，全部从真实 probe 快照读 rect：

- 步骤1 初始页面无浮层；步骤2~5 依次点开 File/Edit/View/Run，每步浮层必须精确贴在该 trigger 下方
  （`gx-placement=bottom-start`：浮层 x = 锚点 x，浮层 y = 锚点底 + `gx-offset`）；
- 步骤6~8 连续切换（不关闭直接点另一个），浮层必须跟随最后点击的 trigger，不串行、不残留；
- 步骤9 关闭后重开，位置仍正确。

核心因果断言 `assertOverlayAt` 校验三点：浮层锚点 id 能匹配到树中该 trigger 的 `gx-anchor-id`、
浮层水平贴锚点左边、垂直贴锚点底+offset。任一不符即报"弹出位置与点击位置不对应"。

缺陷注入验证（证明测试真能抓 bug、不是永远绿）：
- 把 `menuPopup` 的 `offset` 从 2 改成 40 → 步骤2~9 全部报垂直偏差 38px；
- 把 `placement` 从 `bottom-start` 改成 `bottom-end` → 靠右的 Run 菜单报水平偏差 165px
  （`bottom-end` 让浮层右对齐到 trigger 左边，正是"点右边弹左边"的错位观感）。

排查过程中同时发现并修复一个真实 bug：`ui/app.go::menuTrigger` 的 `tone` 是静态求值
（build 时锁定为 `"muted"`，早于点击），导致点开菜单后 trigger 高亮不跟随——用户感知为
"点了 File、弹出的也是 File 菜单，但高亮不在 File 上"。已改为 `func() string` getter，
与之前 `tabItem` 的同款修复一致。

**全量重建路径也已覆盖**：`TestPopoverSurviveFullRebuild` 用 `AppDriver.Reload()`
（走真实 `app.Render(Playground)`：teardownTree + 新树 + needsFullSync）复现桌面端
"主题切换/Run/分隔条拖拽"那条全量重建路径。菜单打开时全量重建两次，浮层仍精确贴在
所点 trigger 下方——证明 Popover 的全局递增 uid 在同一次 build 内自洽，重建不导致锚点失配。
`Reload()` 已是 `probe.AppDriver` 接口方法（`gox-core/runtime/probe/offscreen.go`），GPU 与 Skia driver 均实现。

### 追查"点击后激活色慢一拍"抓到的真 bug

用户报"点下去之后，要等代码区变动了，左边那行才变激活色，感觉很卡"。根因不是帧调度，
而是**固定 OpFor 集合里的静态求值**：项目树行建好后不增删，切换示例只改 `SampleIndex`
signal、行不重建，若 tone 传的是 `projectRowFg(n)` 的静态求值结果（build 时锁定），
激活色就停在初始态，要等下一次整树重建（Run/代码区更新）才刷新。

- `ui/tree_highlight_test.go::TestProjectTreeHighlightFollowsSelection`：只 build 一次树，
  切换示例后断言两行文字色即时对调。修复前两行颜色纹丝不动（实测复现）。
- 同类修复：`sampleRow`（示例库行）、`notifText`（通知状态）。
- **隐藏陷阱**：`scene.Prop` 只把 `func() any` 当动态 getter；`func() string` 会被当
  静态值。之前给 `menuTrigger` 加的 tone getter 写成了 `func() string`，其实一直没生效。
  统一改为 `func() any`，`TestMenuTriggerHighlightFollowsOpen` 守护——注入 `func() string`
  即变红。这是"点了菜单但高亮不在那个菜单上"的真正原因。

三处缺陷注入均已验证测试能抓到，非永远绿。

诚实边界：生产与回归单轨走 GPU 的 `place_overlay`（双后端 era 曾逐行核对 Skia/GPU 算法一致）；
受控离屏环境下（逐个点击、连续切换、打开后 resize、菜单打开时全量重建）浮层定位全部正确，
未稳定复现用户手动偶发的错位。该场景已被剧本测试 + 两轮缺陷注入固化；若再次出现，请提供
具体窗口尺寸/点击菜单/弹出位置，据此再加步骤继续抓。

## 响应式"静态求值"缺陷：判定规则与全系统排查

一类隐蔽 bug：组件 prop 本应传 signal getter，却传了读信号函数的**静态求值结果**（`foo()` 而非 `func() any { return foo() }`），导致信号变化后 UI 永不刷新。

**判定规则**（读 `bindLeaves`/`Prop` 实现得出，非猜测）：
- `scene.Prop` 只把 `func() any` 当动态 getter；其他函数类型（`func() string`/`func() bool`）与静态值都求值一次锁定。
- `bindLeaves` 对承载 `*Instance` 的 `OpDynChild` slot（`stableChildComp`）**不建 effect**，只递归进子树。所以外层 `func() any{ return widgets.Text(...) }` 里读的信号不会被追踪——只有 Text 内部 `Prop` 生成的 getter 才追踪。
- 结论：
  - ✅ **style getter 内读信号**（`func() any{ return Style{Width: foo()} }`）→ 叶子 attr effect 追踪，能更新。
  - ✅ **prop 传 `func() any` getter** → 追踪，能更新。
  - ❌ **Text/Icon/Heading 的 `value`/`tone`/`color` 传静态求值结果**（读信号函数返回值）→ 永不更新。
- 特例：`Popover` 对 `open: func() bool` 显式兑现（popover.go:97-101），不属于此问题。

**本轮全系统排查**（脚本扫描全部源文件 widget Props + 人工判定，两 app + widgets 库）：

| 位置 | 症状 | 修复 | 守护测试 |
|---|---|---|---|
| `gox-idea/ui::memoryIndicator` | 内存指示文本 build 时锁定为空，SetMemStats 后不刷新 | `value: memText()` → `func() any` | `TestMemoryIndicatorFollowsMemStats` |
| `playground/ui::statusText` | 状态栏 Ln/Col/行数编辑后不变 | `value: EditorStatus()` → `func() any` | `TestStatusTextFollowsEditor` |
| `playground/ui::previewPane` | 预览标题切换示例后停留旧示例 | `value: Samples()[SampleIndex()]...` → `func() any` | `TestPreviewTitleFollowsSample` |
| `playground/ui::sampleRow` | 示例列表激活色切换后不跟随 | `tone: sampleRowFg(i)` → `func() any` | `TestSampleRowHighlightFollowsSelection` |

加上此前几轮修复的 `projectRowText`/`sampleRowFg`(gox-idea)/`menuTrigger`/`tabItem`/`statusBar`/`breadcrumb`/`terminal`/`notifText`，这类问题已全量扫过一遍。测试均用真实 app 接线（`BindStructural` + `BindLeafEffects`），4 处全部做了缺陷注入验证（改回静态即变红，非永远绿）。安全项（主题 token、基于静态 label 的 `projectIconTone`、style getter 内的布局/内存尺寸）已逐一判定并记录，未盲改。

## 虚拟滚动的"滚出空白"缺陷：内容/视口收缩未夹紧

编辑器 `EditorState.scrollTop` 夹紧到 `[0, maxScroll]`，`maxScroll = lineCount × 22 - viewH`。
发现两处只在写入 scrollTop 时夹紧、却在 `maxScroll` 缩小后不重夹的路径，导致 scrollTop
越过新内容底部 → 代码区滚出大片空白、行号消失（用户观感"滚动有问题"）：

| 触发 | 根因 | 修复 | 守护测试 |
|---|---|---|---|
| IDE 拖动终端分隔条，编辑器视口**变高** | `SetViewportHeight` 只改 viewH，不重夹 scrollTop（实测残留 1752 > 新上界 1322，空白 430px） | 改完 viewH 后调 `SetScrollTop` 重夹 | `TestScrollTopClampWhenViewportGrows` |
| 长文档滚到底后**逐行删**大量行 | `applyRopeDelta`/`setSourceFromRope` 更新 lineCount 后不重夹（100→10 行，scrollTop 残留 1752，应 0） | 两处 lineCount 更新后调 `clampScrollToContent()` | `TestScrollTopClampWhenLinesDeleted` |

`SetText`（整篇替换）本就显式归零，不受影响。`clampScrollToContent` 只在越界时写信号，
正常编辑每次仅做镜像比较，无额外重绘成本。两个测试均用真实接线、做了缺陷注入验证
（禁用夹紧即变红）。回归脚本新增 `core-scroll` 套件纳入这两个用例。

## 全量单轨到 GPU 离屏（llvmpipe 软件模拟）

**决策**：不再维护 Skia CPU 光栅这套"第二渲染后端"。生产桌面 app 本就只用
Rust/wgpu（`app.Use(rb.NewBackend())`），probe 测试、offscreen CLI、回归脚本也随之
全部切到 GPU 离屏，无硬件 GPU 时由 Mesa llvmpipe（`wgpu` 经 GL 后端）软件模拟——
**同一套 WGSL 管线，软件执行**。Skia 后端代码保留，但仅用于 `gox-probe snapshot/run`
的声明式场景探针与 `threeway-parity.sh` 的语义交叉校验，不再参与真实 app 回归。

**关键障碍与解法**：GPU probe 原先缺绝对坐标观测面（只能从 `MeasuredSize` 拿
w/h，x/y 恒 0），直接切换会让所有位置断言失效。解法是复用 Rust 已有的全节点
布局盒 `DisplayList.node_boxes`（scan 全树收集，含静态节点），新增：
- `gx_offscreen_node_boxes` C ABI：导出 `(nid,x,y,w,h)` + `text_ops` 计数；
- 浮层 override 同步：scan 阶段记录的浮层是布局流原始坐标，在 `place_overlay`
  算出目标位置后同步进 node_boxes，观测面与绘制一致；
- Go `GPUProbeDriver.boxProvider` 改用导出坐标，`findNodeAtPointGPU` 用它做
  坐标→节点命中（Skia 靠 Hits，GPU 靠 node_boxes，同口径）。

**迁移结果**：
- gox-idea：交互/场景/popover/offscreen 全切 GPU；`assertOverlayAt` 从"硬编码
  x 指纹"改成"点击落在命中锚点矩形内"（跨后端通用，且更严谨）；
- desktop-demo：PULSE 交互/离屏全切 GPU（注释"无 GPU 入口"已过时）；
- CLI：`-offscreen` 固定 GPU，`-gpu` flag 与 Skia CPU 分支移除；
- 回归脚本：截图采集只跑 gpu-offscreen 一种模式。

**验证**：全套 21 断言用例 + 2 GPU 截图采集全绿。**缺陷注入**：禁用 GPU 绝对
坐标导出后，位置/交互/场景测试全红——证明单轨测试真实依赖并覆盖这条新链路，
不是永远绿。

**保留项（诚实说明）**：三端一致性脚本 `threeway-parity.sh` 仍跑 Skia/Yoga 一
角——它是**样式语义交叉校验**（rect/text-dy/order/hit 在两套布局引擎上一致），
属编译器层正确性验证，不是第二套生产后端。Web/wasm 后端同样保留（浏览器目标）。

## 已知差异（诚实记录，不掩盖）

- **折行口径**：Rust `wrap_text` 与 Skia 测量在极窄盒（如 10px 字号的菜单项 18px 宽）上的折行判定略有差异（GPU 把 "File" 折成两行），文字仍可见，属跨后端测量精度边界，不影响可读性。
- **GPU adapter**：无 Vulkan ICD 时 wgpu 用 llvmpipe/软件 adapter 仍走真实 WGSL 管线；完全无 adapter 则 `gx_offscreen_available()` 返回 0，`gx_offscreen_render_scene` 返回错误码 2（明确上报，绝不回退 CPU 冒充 GPU）。

## 协议与扩展

- 协议定义在 `gox-core/runtime/probe`（纯 Go，只依赖 scene）：
  - `Driver` 五方法 + 可选 `AppDriver`（LoadApp/Trace/Resources/Resize/WaitIdle/Reload）；
  - `Snapshot/TreeNode/Action/Assertion/DiffResult/RenderTrace/ResourceStats`；
  - `OffscreenConfig/DeterminismConfig/RenderMode` + 真实 app 注册表 `RegisterApp/Apps`；
  - 断言引擎 + Golden diff 引擎。
- 新增后端：实现 `probe.Driver`（+可选 `AppDriver`），在 `newDriver` 注册即可。
- 输出全部为 JSON，便于 CLI / HTTP 服务 / MCP 工具消费。
- **架构约束**（写进 `offscreen.go` 包注释）：不重造 Layout、不 Mock Renderer、不绕过组件生命周期/响应式、GPU 走真实路径、固定时钟/字体/DPI/尺寸、Offscreen 与正常窗口共享绘制逻辑。
