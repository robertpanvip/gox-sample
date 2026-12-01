#!/usr/bin/env bash
# 重建 GX 编译产物（.gx -> 同名 .go）。
#
# 本仓库只入库 GX 源码，编译产物 .go 不入库（见 .gitignore）。clone 后或
# CI 构建前跑本脚本，把所有 .gx 转译回源码树原位，随后即可正常 go build/test。
#
# 用法：
#   bash scripts/rebuild_generated.sh
#
# 前置：兄弟仓 ../gox-core 存在（CI 已 checkout；本地需与 gox-core 同级放置）。
# 环境变量：
#   GOX_BIN  指定现成的 gox 二进制路径，跳过构建步骤（可选）。

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
COREROOT="$(cd "$REPO_ROOT/../gox-core" 2>/dev/null && pwd || true)"

cd "$REPO_ROOT"

# 1) 准备 gox 二进制
if [ -n "${GOX_BIN:-}" ]; then
  GOX="$GOX_BIN"
  [ -x "$GOX" ] || { echo "GOX_BIN 不可执行: $GOX" >&2; exit 1; }
else
  if [ -z "$COREROOT" ] || [ ! -d "$COREROOT" ]; then
    echo "未找到兄弟仓 ../gox-core，无法构建 gox。请设置 GOX_BIN 或把 gox-core 放到同级目录。" >&2
    exit 1
  fi
  GOX="$COREROOT/.gox-rebuild-bin"
  echo "构建 gox ($COREROOT/cmd/gox) ..."
  (cd "$COREROOT" && go build -o "$GOX" ./cmd/gox/)
fi

# 2) 找出所有"应产物"的 .gx：仅当源码树里曾有同名 .go（现已删除，靠 .gitignore 白名单判定）
#    直接复用 .gitignore 里列出的产物路径，保证生成集合与忽略集合严格一致。
mapfile -t PRODUCTS < <(awk '/^# GX 编译产物/{f=1;next} f&&/^\//{gsub(/^\//,"");print;next} f&&NF==0{exit}' .gitignore)

if [ ${#PRODUCTS[@]} -eq 0 ]; then
  echo "未在 .gitignore 找到产物清单，无法重建。" >&2
  exit 1
fi

echo "重建 ${#PRODUCTS[@]} 个产物 ..."
for go_path in "${PRODUCTS[@]}"; do
  gx_path="${go_path%.go}.gx"
  if [ ! -f "$gx_path" ]; then
    echo "  跳过（无源码）: $gx_path" >&2
    continue
  fi
  "$GOX" build "$gx_path" -o "$go_path" >/dev/null
  echo "  OK  $go_path"
done

echo "产物重建完成。"
