# 分层 CI 配置（架构整改阶段 5，P1-7）

> 本目录**不会被 GitHub Actions 执行**——生效路径只有 `.github/workflows/`。
> 当前 OAuth token 缺 `workflow` scope，无法推送 `.github/workflows/`，
> 因此分 5 层的配置先在此备好，待有权限账号 `cp` 到生效路径启用（见文末启用步骤）。

## 分层策略（5 层）

| 层 | 文件 | 触发 | 内容 | 耗时目标 |
|---|---|---|---|---|
| PR 快速 | `pr-fast.yml` | PR 到 main | gox-core probe 单测 + `go build ./...`（全 module），不含 GPU | < 3 min |
| PR 集成 | `pr-integration.yml` | PR 到 main | 阶段 3 真实应用矩阵 `run_app_automation.sh`（GPU 离屏） | < 8 min |
| 跨后端 | `cross-backend.yml` | PR 改 conformance/后端 probe + 手动 | 阶段 4 `run_conformance.sh` 四级一致性 | < 8 min |
| Nightly | `nightly.yml` | 定时 02:00 UTC + 手动 | 阶段 5 `run_ai_automation.sh`：fuzz 复现 + stress 增长曲线 + report | 不限 |
| Release | （沿用各仓既有 `release.yml`） | tag push | 构建产物发布 | 按产物 |

**关键约束**：GPU 压力测试（stress/fuzz）**只在 Nightly** 运行——避免 PR 每次跑长稳拖慢反馈；
PR 集成层只跑短应用矩阵，不跑长稳。

## paths 联动（跨仓协议变更触发多仓测试）

Probe 协议在 `gox-core/runtime/probe/` 定义，被所有后端实现。协议变更必须触发下游兼容性测试，
否则"接口改了但后端没跟上"会被漏掉。各仓 workflow 用 `paths:` 监听本地 vendored 的 core probe
契约副本 / go.mod 中 core 版本变化；在 monorepo 联调场景由 `workflow_call` 复用：

```
gox-core probe 变更 → 触发 gox-backend / gox-backend-gpui / gox-sample / gox-sample-gpui 的
                     PR 集成 + 跨后端层（通过 repository_dispatch 或 workflow_call 联动）
后端 probe 变更     → 触发 gox-sample 真实应用矩阵 + gox-sample-gpui 一致性
```

本目录的 `pr-integration.yml` / `cross-backend.yml` 均含 `workflow_dispatch`，
可由上游仓在协议变更后通过 `gh workflow run` / `repository_dispatch` 手动或自动拉起。

## 启用步骤（需 workflow scope 权限）

```sh
cp .github/workflows-test/pr-fast.yml        .github/workflows/
cp .github/workflows-test/pr-integration.yml .github/workflows/
cp .github/workflows-test/cross-backend.yml  .github/workflows/
cp .github/workflows-test/nightly.yml        .github/workflows/
git add .github/workflows/ && git commit -m "ci: 启用分层 CI（PR快速/集成/跨后端/Nightly）" && git push
```

启用后核对 `diff -q .github/workflows/<name> .github/workflows-test/<name>` 一致。
