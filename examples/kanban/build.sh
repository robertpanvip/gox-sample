#!/usr/bin/env bash
# 从 GX 唯一真源构建 Kanban 桌面应用。
#   app.gx  —— UI 真源（GX 声明式组件）
#   dist/   —— gox dist 生成的编译目标（转译产物 + 手写依赖 + go.mod），不入库
#   main.go / model.go / bridge.go —— 手写维护的依赖，镜像进 dist
set -euo pipefail
cd "$(dirname "$0")"

GOX="${GOX:-gox}"
echo "[1/2] gox dist：转译 app.gx + 镜像手写依赖 -> dist/"
"$GOX" dist . -out ./dist

echo "[2/2] 编译 dist -> gox-kanban"
( cd dist && GOWORK=off go build -o ../gox-kanban . )

echo "完成：./gox-kanban"
