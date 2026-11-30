# Gox 桌面 Demo —— PULSE 实时数据看板

这是从 **GX 源码 → Go 编译 → Rust/wgpu 真实窗口渲染 → 交互** 的端到端可运行 demo。
它把 signal 响应式、JSX 组件、事件、Rust/wgpu 后端、Taffy 布局、**预制控件库**、
**真实键盘输入**串成一个有审美的深色数据看板。

> **后端已收敛（2026-11）**：本 demo 的生产窗口与 Offscreen 自动化测试统一走
> **Rust/wgpu 单轨**（`gxapp.Use(rb.NewBackend())`，无硬件 GPU 时由 Mesa llvmpipe
> 软件模拟）。早期版本用 GLFW + Skia + Yoga，那段实现与文档（含下文的布局/样式/
> 线程模型小节）属**历史架构记录**，代码已切换到 `main.go` 中的 V2 装配；
> 控件库已在 gox-core `widgets`，不再是 skia 后端子包。读历史小节时请以此为准。
> 真实的 probe 断言（首屏/交互因果/滚动/确定性 Golden）见同目录 `*_probe_test.go`。

![运行效果](./preview.png)

## 一句话运行

```bash
# 在有 X11 显示的 Linux 上（无显示可用 xvfb-run）：
xvfb-run -a go run .
```

- 深墨蓝背景铺满窗口，顶部品牌区 + LIVE 状态徽章。
- 三张圆角 KPI 卡片：`REQUESTS`（青，每 1.4s 自动 +1）、`THROUGHPUT`（紫，computed 派生）、`UPTIME`（橙）。
- `SYSTEM LOAD` 进度条宽度由 computed 实时驱动，随数值联动。
- **OPERATOR CONSOLE**：一个真实可输入的文本框，点击聚焦（青色边框 + 闪烁光标），
  键入/退格实时写回 signal，下方 `Hello, …` 同步更新。
- 点击 `+ BOOST` / `- RESET` 即时增减 10，`CLEAR` 清空输入框；图表与卡片同步刷新。
- `ESC` 或 `Ctrl+Q` 退出。

## 预制控件库（widgets）

**所有 KPI 卡片、徽章、进度条、输入框、按钮都不是业务手写的样式**——它们来自
gox-core 的预制组件库 `github.com/robertpanvip/gox-core/widgets`（后端无关，产出场景树）。
业务 JSX 只描述语义，外观（配色/圆角/描边/间距/字号）全部沉淀在控件库：

```jsx
import widgets "github.com/robertpanvip/gox-core/widgets"

<widgets.row gap="14">
  <widgets.card title="REQUESTS" tone="cyan" width="196">…</widgets.card>
  <widgets.card title="THROUGHPUT" tone="purple" width="196">…</widgets.card>
</widgets.row>
<widgets.badge label="LIVE" tone="green" dot/>
<widgets.progress value={loadPct} tone="cyan" label="…"/>
<widgets.button label="+ BOOST" variant="primary" onClick={…}/>
```

| 控件 | 关键 props | 说明 |
|---|---|---|
| `widgets.button` | `label` `variant`(primary/secondary/ghost/danger) `width` `onClick` | 预制按钮，配色随 variant |
| `widgets.input` | `id` `value` `placeholder` `onInput` `width` `tone` | 受控输入框，真实键盘输入（见下） |
| `widgets.card` | `title` `tone` `width` `padding` `children` | 圆角描边卡片 + 强调色标题 |
| `widgets.badge` | `label` `tone` `dot` | 小徽章，可选前置圆点 |
| `widgets.progress` | `value`(0-100) `width` `tone` `label` | 进度条，宽度钳制到 0-100% |
| `widgets.divider` | `width` | 分隔线 |
| `widgets.row` / `widgets.col` | `gap` `align` `justify` `width` `children` | Flex 容器 |

组件库**只依赖 host 的 `gxscene`/`signal`**，不依赖任何绘制后端代码——它产出的是
「带样式属性的场景树」，任何理解这些 additive 属性的后端都能画。因此控件库放在
gox-core、后端可独立替换：`runtime/`、`pkg/`、`cmd/` 一行未改。

GX 侧用小写 `widgets.button` 书写，编译器按 Go 来源约定还原为 `widgets.Button` 导出名。

### 真实键盘输入如何闭环

Input 采用受控组件契约：`value` 是当前文本的值 getter，`onInput` 是回写回调。
signal 作为 JSX 属性会被编译器自动解引用成值 getter（`value={name}` → `func() any{return name()}`）。

```jsx
<widgets.input id="operator" value={name}
  onInput={widgets.bindInput(func(s string) { name = s })}/>
```

- `widgets.bindInput(fn)` 把 `func(string)` 包装成 `onInput` Handler，新文本从
  `EventContext.Synthetic.Data["text"]` 取出后回调 `fn` → 写 signal → 重绘 → 显示更新。
- **焦点**：点击命中的若是输入框（含其文字子节点），`widgets.Focus(node)` 写入全局焦点
  id（signal）；边框/光标 getter 读它 → 自动重绘高亮。用业务传入的稳定 `id` 作标识，
  因为嵌在动态 `children` 插槽里的组件会被反复重建，随机 token 会失效。
- **键盘**：窗口层的字符键（可打印字符）与 Backspace 经
  `widgets.InputChar/InputBackspace` 读焦点节点当前 value、算新文本、派发 `onInput`。
- **光标闪烁**：包级 blink signal 由后台 goroutine 每 530ms 翻转，光标 getter 读它 → 闪烁。
- **中文 / CJK 输入**：窗口层收到的是 Unicode rune，输入法上屏的汉字经 `InputChar`
  按字节追加、退格按 rune 删除（不会切出半个 UTF-8 字节）。当前 Rust/wgpu 后端用
  glyphon + go-text  shaping，按字体分段绘制；measure 与绘制共用同一套字形度量，
  混排宽度与落笔一致、不溢出。（早期 Skia 版本用 `backend/skia/font.go` 的
  `UnicharToGlyph` + `cjkFamilies` 候选列表，属历史实现。）
  注：窗口层不处理输入法「组合中」的预编辑串，候选词 UI 由系统 IME 提供，仅最终上屏字进入输入框。

GUI 适配层只需在命中/键盘回调里调 `widgets.Focus / InputChar / InputBackspace`，
无需理解控件内部结构和样式。

## 完整链路（这个 demo 证明了什么）

| 层 | 组件 | 职责 |
|---|---|---|
| 业务 | `app.gx` | GX 源码：signal、`Signal.computed` 派生、JSX + 预制控件、`onInput`/`onClick` handler、goroutine 实时流 |
| 编译 | `gox build` | 把 `app.gx` 编译为 `main.go`（signal.New / gxscene.Render / gxapp.Use / widgets.* 调用） |
| 响应式 host | `runtime/app` + `runtime/scene` + `runtime/signal` | signal 写入 → 精确更新场景树 → 自动触发窗口重绘（**零改动**） |
| 渲染后端 | `gox-backend/rust`（`gxapp.Use(rb.NewBackend())`） | 场景树 → GRX 协议 → Taffy 布局 + wgpu/WGSL 绘制 + glyphon 文本；无硬件 GPU 时 llvmpipe 软件模拟 |
| 预制控件库 | `gox-core/widgets` | 后端无关的卡片/徽章/进度条/输入框/按钮等，产出带样式属性的场景树 |
| 自动化测试 | `*_probe_test.go` | probe 离屏断言：首屏文本/布局、交互因果、确定性 Golden（GPU 单轨） |

## Flex 布局（Taffy 引擎）

当前 Rust/wgpu 后端的布局由 **Taffy**（Rust 实现）完成，完全在后端内部，**核心运行时零感知**。
JSX 属性原样进入 `Node.Props`，后端解释语义。下表属性语义三端一致（Web DOM / 历史 Skia+Yoga /
当前 Rust+Taffy），由 `threeway-parity.sh` 做语义交叉校验：

| 属性 | 取值 | 说明 |
|---|---|---|
| `flex-direction` | `row` / `row-reverse` / `column`（默认）/ `column-reverse` | 主轴方向 |
| `flex-wrap` | `nowrap`（默认）/ `wrap` / `wrap-reverse` | 换行 |
| `justify-content` | `flex-start` / `center` / `flex-end` / `space-between` / `space-around` / `space-evenly` | 主轴对齐 |
| `align-items` | `flex-start` / `center` / `flex-end` / `stretch`（默认）/ `baseline` | 交叉轴对齐 |
| `align-content` | `flex-start` / `center` / `flex-end` / `space-between` / `space-around` / `stretch` | 多行交叉轴对齐 |
| `gap` / `row-gap` / `column-gap` | 像素数（如 `12` / `"12px"`） | 统一 / 行 / 列间距（**原生支持**） |

> **组件透明性**：`NodeFragment`（组件槽 / 条件分支 / keyed 列表的 `#frag`）用
> `display: contents` 语义——自身不产生布局盒子，children 直接参与父容器 flex 排版，
> 否则 `Row > Card` 的多层组件包装会让横排退化成竖排。
>
> 历史注记：早期 Skia 后端曾用纯 Go 的 `kjk/flex`，后升级为 Yoga 3.x（CGO）；
> 当前 Rust 后端改用 Taffy，不再有这份 CGO 布局依赖。属性语义保持一致。

## 视觉样式（圆角 / 描边 / 样式继承）

看板的圆角卡片、描边、协调配色全部由后端 additive 属性实现，核心零改动：

| 属性 | 说明 |
|---|---|
| `border-radius` | 圆角半径，走 Rust/wgpu 的 SDF 圆角矩形（instanced quad），自动钳制到短边一半 |
| `border` + `border-width` | 描边颜色与宽度，走 SDF 描边环 |

文本节点 Props 通常为空，`color`/`font-size`/`weight` 写在父元素上由后端沿祖先链继承，
且布局 measure 用同样的字号，保证布局尺寸与实际绘制一致。

**关键解耦结论**：业务只依赖 host 的 `gxapp` / `gxscene` / `signal` 与后端无关的
`gox-core/widgets`；生产后端经 `gxapp.Use(rb.NewBackend())` 注入。host 的 `runtime/`、
`pkg/`、`cmd/` **一行都没改**——这正是"后端可剥离、依赖单向"结论的实证。

## 从 GX 重新生成 main.go

```bash
# 仓库根：构建 gox CLI
cd ../.. && go build -o /tmp/gox ./cmd/gox
cd examples/desktop-demo
/tmp/gox build app.gx -o main.go
go run .
```

> 注意：当前 GX 编译器对「JSX 元素跨行缩进」有一个边界缺陷（跨行时会多生成一个闭合括号
> 导致生成代码语法错误）。本 demo 的根视图写成**紧凑单行**规避了它。这也是本 demo
> 顺带暴露的一个待修编译器问题。

## 依赖与构建说明

- 本目录是**独立 Go module** `gox-desktop-demo`，通过根 `go.work` 与 host、gox-backend 联调。
- 依赖 host `gox-core`、生产后端 `gox-backend/rust/go`（module `gox-backend-rust`）、
  以及 `gox-core/widgets` 预制控件库，均为本地 `replace`。`go.mod` 中仍保留的
  `gox-backend-skia` 依赖是早期实现的残留，运行时不使用。
- Rust 静态库由 `gox-backend/rust/rust/build.sh` 构建并剥离 LLVM bitcode section；
  无硬件 GPU 时 wgpu 走 Mesa llvmpipe（软件模拟），无需独立显卡。

### 线程模型（真实 GUI 的关键）

signal effect 会在**写入方 goroutine**里触发场景树更新，后端把变更累积成增量帧；
真正的窗口绘制由 Rust 侧 winit 事件循环在窗口线程执行，键盘/焦点事件在该线程派发，
经 widgets 层写 signal 触发下一帧重绘。（早期 GLFW+Skia 版本的 GL 主线程约束属历史实现。）

## 文件清单

- `app.gx` — GX 源码（应用逻辑，使用预制控件）
- `main.go` — 应用装配与 `gox build` 生成的场景树；`gxapp.Use(rb.NewBackend())` 切到 Rust/wgpu；含 `-offscreen` 分支
- `offscreen_probe_test.go` / `interaction_probe_test.go` — probe 自动化测试：GPU 离屏首屏断言、交互因果、确定性 Golden
- `go.mod` / `go.sum` — 独立 module 依赖
- `preview.png` — 运行效果截图（含聚焦输入框与实时输入态）
