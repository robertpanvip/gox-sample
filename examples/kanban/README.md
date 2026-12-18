# GoX Kanban — 看板桌面应用

用 GoX（`.gx` → Go + Rust/wgpu 原生渲染）实现的看板桌面应用，参考 [Kanri](https://github.com/kanriapp/kanri) 的 UI/交互，clean-room 重写，未复制其源码（Kanri 为 GPL-3.0，本项目不引入该协议代码）。

![preview](preview.png)

## 功能

- 多看板切换（产品研发 / 生活清单），本地 JSON 自动持久化（`os.UserConfigDir`）
- 看板列（待办/进行中/待验收/已完成）+ 卡片 + 标签 + 子任务进度条
- 实时搜索过滤卡片、深色/浅色主题、看板/列/卡片增删
- 修改标题：点击看板/列标题的 ✎ 轮换名称
- **原生拖拽排序**：卡片跨列移动、列重排；`dataTransfer` 真正经 backend 原生事件链路往返
- 全部 UI 由 GX 声明式语法描述，响应式状态走 `signal`

## 目录与源码

采用「GX 唯一真源 + dist 编译目标」结构：

| 路径 | 职责 | 入库 |
|---|---|---|
| `app.gx` | **GX 声明式 UI 唯一真源**（组件、布局、事件绑定），日常只改它 | ✅ |
| `model.go` | 手写依赖：数据模型（Board/Column/Card/Tag/Task）+ 增删改 + JSON 持久化 | ✅ |
| `bridge.go` | 手写依赖：GX 侧无参 signal getter / 派生视图（displayColumns 等）/ 拖拽入口 | ✅ |
| `main.go` | 手写依赖：桌面入口 + 离屏渲染 + 录制脚本 | ✅ |
| `go.mod` / `go.sum` | 模块定义与依赖锁 | ✅ |
| `build.sh` | 一键构建：`gox dist` → `go build` | ✅ |
| `dist/` | `gox dist` 生成的编译目标：转译产物 `app.go` + 镜像的手写依赖 + 改写后的 go.mod/go.sum，可独立 `go build` | ❌（.gitignore） |

> 为什么 UI 源文件叫 `app.gx` 而不是 `main.gx`：`gox dist` 按 `main.gx → main.go` 命名转译产物，会与手写入口 `main.go` 撞名并覆盖它。改名 `app.gx` 后产物是 `app.go`，与 `main.go` 共存。源码树不再存放转译产物（旧 `main_gx.go` 已删除），产物只在 `dist/`。

## 编译运行

三仓需相邻放置（`gox-core` / `gox-backend` / 本仓），`go.mod` 以相对路径 `replace` 引用。需要 Go 1.27+ 与 Rust toolchain（Rust 静态库须先在 `gox-backend/rust/rust` 用 `build.sh` 生成，或 `scripts/install-rust-prebuilt.sh` 拉取预编译版）。

```bash
# 一键：gox dist 生成 dist/，再编译 dist 出 exe
./build.sh                       # 需要 PATH 里有 gox；或 GOX=/path/to/gox ./build.sh

# 等价的两步手动流程
gox dist . -out ./dist           # 转译 app.gx + 镜像手写依赖 -> dist/
( cd dist && GOWORK=off go build -o ../gox-kanban . )

# 桌面运行
./gox-kanban

# 单次离屏截图 / 录制演示帧序列
./gox-kanban -offscreen -out ./shot
GX_KANBAN_FRESH=1 ./gox-kanban -record -out ./frames
GX_KANBAN_FRESH=1 ./gox-kanban -record -smooth -out ./frames-smooth   # 30fps 流畅拖拽
```

> **依赖版本**：需相邻 `gox-core` 与 `gox-backend` 为较新版本——backend 胶水层使用的 `InputHitCommand.HitInputID/HitInputX`、`TextCommand` offset 字段由 core 的 IME/Input 容器命中特性提供。三仓保持同步即可正常编译，无需任何本地补丁。

## 原生拖拽与 dataTransfer（做到 backend）

拖拽不是应用层 hack，而是打通了整条原生链路（实现在 `gox-backend`，提交 `9d96404`）：

1. **Rust 手势状态机**（`gox-backend/rust/rust/src/drag.rs`）：`pointer_down → 移动越阈值(4px) → pointer_up` 翻译成 HTML5 DnD 事件序列 `dragstart → dragover* → drop + dragend`，7 个单测覆盖阈值/事件序列/载荷会话。
2. **dataTransfer 双向通道**：源在 `onDragStart` 调 `rb.SetDragPayload(json)` 经 C ABI `gx_drag_set_payload` 写入 backend 进程级载荷槽；`dragover/drop` 事件由 backend 填入 wire 的 `data_transfer` 字段回投；目标在 `onDrop` 用 `e.Synthetic.DataTransfer()` 读回同一载荷，等价于浏览器 `setData/getData`。
3. **事件回投**：`Window.reliable()` 把 `drag` 列为可靠事件（drop 不会被高频 dragover 合并覆盖）；Go `InputEvent.EventContext` 把 `data_transfer` 映射到 `EventFieldDataTransfer`；桌面 dispatcher 把 drag 事件族派发到场景树。
4. **编译器/Core 零改动**：`onXxx` 一律识别为事件，`onDragStart/onDragOver/onDrop` 直接可用；Core 已有 drag 事件常量与 `.DataTransfer()`。

Kanban 侧：`CardView.onDragStart` 写载荷，`ColumnView.onDragOver/onDrop` 高亮并落位，`handleDrop` 按载荷类型分派卡片移动或列重排。离屏录制用 `dragBeginCard → (backend 载荷槽) → dragDropFromBackend` 演示真实往返。

## 已知限制

- **富文本降级**：卡片描述为纯文本（非 tiptap WYSIWYG）。
- **图标不依赖 emoji**：精简环境无 emoji 字形（显示豆腐块），改用固定色板 + 字母徽标，跨平台零字形依赖。
- **离屏录制的机制**：离屏 probe 的 `Snapshot` 不会因 signal 变化重算 For 列表，因此录制时每个场景都重新 `LoadApp` 构建全新场景树来呈现列表结构变化。真实窗口里 signal 变化走增量更新，无此限制。
