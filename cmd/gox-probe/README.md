# gox-probe — AI UI 探针

让 AI 能**观察**（P0）和**测试**（P1）gox UI，覆盖 Skia / Rust / Web 三端，共享统一协议。

设计原则：**先做观察+测试的硬能力，不做 AI 视觉评判**。视觉评判必须建立在结构化
Snapshot 之上，是更上层的事，故本工具只产出可 JSON 序列化的观测/断言/diff 结果。

## 三阶段

| 阶段 | 能力 | 状态 |
|---|---|---|
| **P0 观察** | 截图 PNG、结构化节点树、布局信息、自动启动（headless Load） | ✅ |
| **P1 测试** | 点击/输入/滚动/按键、UI 断言、Golden Diff（像素 + 树） | ✅ |
| **P2 维护** | CI 回归编排、失败报告、用例自动生成 | 后续 |

## 三端能力矩阵

`gox-probe capabilities` 实时输出：

| 后端 | 截图 | 树/布局 | 事件 | 说明 |
|---|---|---|---|---|
| **skia** | ✅ | ✅ | ✅ | headless raster，全能力；像素级 Golden 用此端 |
| **rust** | ❌ | ✅ | ✅* | 真实 frame 经 mirror 接收；无生产 readback；*事件在 Go 侧按场景树派发验证一致性 |
| **web** | ❌ | ✅ | ✅ | native memDriver 的 DOM 镜像；像素截图需浏览器 CDP |

能力差异通过 `Capabilities` 诚实声明，AI 据此选择：需要像素比对用 Skia，需要验证
Web CSS 透传用 Web，需要验证 Rust 协议接收用 Rust。

## 命令

```sh
# 能力矩阵
gox-probe capabilities

# P0 单帧观测（截图 + 树 + 布局）
gox-probe snapshot -backend skia -scene scene.json -png shot.png -out snap.json

# P1 声明式脚本：load → [actions] → snapshots → assertions → golden
gox-probe run -backend skia -script flow.json -out result.json

# Golden 像素 diff（独立）
gox-probe golden -base base.png -cur cur.png -tol 0
```

## 场景 JSON（与 threeway cases.json 的 node 结构一致）

```json
{
  "viewport": [360, 240],
  "root": {
    "kind": "div", "name": "root",
    "props": {"width": "360", "height": "240", "bg": "#0f172a"},
    "children": [
      {"kind": "text", "text": "Checkout"},
      {"kind": "div", "name": "buyBtn", "props": {"width": "120", "height": "44", "bg": "#f43f5e"}}
    ]
  }
}
```

`name` → `gx-name`，作为稳定选择器（断言/交互的 `node` 字段用它）。

## Flow 脚本

```json
{
  "backend": "skia",
  "scene": { ... },
  "snapshots": [
    {"label": "@begin-init", "screenshot": true, "png_path": "base.png", "with_tree": true},
    {"label": "after", "screenshot": true, "png_path": "after.png", "with_tree": true}
  ],
  "actions": [
    {"kind": "click", "x": 60, "y": 50},
    {"kind": "input", "node_id": "nameInput", "value": "Alice"},
    {"kind": "wheel", "x": 180, "y": 120, "dy": 100}
  ],
  "assertions": [
    {"kind": "text", "text": "Checkout"},
    {"kind": "exists", "node": "buyBtn"},
    {"kind": "attrs", "node": "buyBtn", "attr": "bg", "value": "#f43f5e"},
    {"kind": "rect", "node": "buyBtn", "x": 0, "y": 30, "w": 120, "h": 44, "tol": 1}
  ],
  "golden": {"kind": "pixels", "base": "@begin-init", "tol": 0}
}
```

- `snapshots[].label` 以 `@begin` 开头 = 动作前采集（基线），否则动作后采集。
- 动作类型：`click` / `dblclick` / `input` / `change` / `scroll` / `wheel` / `key` / `focus` / `hover`。
- 断言类型：`text` / `exists` / `count` / `attrs` / `rect` / `tree` / `node`。
  - `attrs.value` 前缀 `!` 表示反向断言（不等于）。
  - `text` + `value:"!..."` 表示不包含。
- `golden.kind`：`pixels`（两张截图像素 diff）/ `tree`（@begin 基线与动作后快照的结构 diff）。

声明式 Scene 无事件 handler，交互类 flow 建议在 Go 侧用 adapter 直接测（见各后端
`probe_driver_test.go` 的 `TestProbeDriverClickChangesUI`——点击改状态后 Golden 检出差异）。

## 协议与扩展

- 协议定义在 `gox-core/runtime/probe`（纯 Go，只依赖 gxscene）：`Driver` 接口 +
  `Snapshot/TreeNode/Layout/Action/Assertion/DiffResult` + 断言引擎 + Golden diff 引擎。
- 新增后端：实现 `probe.Driver` 的 5 个方法（Name/Capabilities/Load/Snapshot/Apply/Close），
  在 `newDriver` 注册即可。
- 输出全部为 JSON，便于 CLI / HTTP 服务 / MCP 工具消费。
