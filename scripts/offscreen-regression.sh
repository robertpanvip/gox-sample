#!/usr/bin/env bash
# GX Offscreen 回归（P0/P1 基础设施）。
#
# 在无显示器/CI 环境跑真实 GX 应用（desktop-demo / gox-idea）的
# CPU + GPU 两种离屏模式，产出截图 + 结构化诊断 + 汇总报告。
#
# 用法：
#   XDG_RUNTIME_DIR=/tmp/runtime-root ./scripts/offscreen-regression.sh [输出目录]
#
# 约束：
#   - 不依赖真实显示器；固定时钟/DPR 保证截图可重复；
#   - CPU (cpu-raster) 与 GPU (gpu-offscreen) 分别跑、分别报告，互不替代；
#   - 无 GPU adapter 时 GPU 用例标记 skip（不回退 CPU、不算通过）。
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/_offscreen-report}"
mkdir -p "$OUT"

export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/tmp/runtime-root}"
mkdir -p "$XDG_RUNTIME_DIR"

# 报告用 TSV 累积：app<TAB>mode<TAB>status<TAB>detail
REPORT_TSV="$OUT/.cases.tsv"
: > "$REPORT_TSV"

log() { printf '[offscreen] %s\n' "$*"; }

run_case() {
  local app="$1" mode="$2"; shift 2
  local dir="$OUT/$app-$mode"
  mkdir -p "$dir"
  log "RUN  $app / $mode"
  local out
  if out="$("$@" 2>&1)"; then
    local png count mode_seen
    png="$(find "$dir" -name '*.png' -print -quit)"
    count="$(grep -c '"kind":' "$dir"/*.json 2>/dev/null | head -1 | cut -d: -f2)"
    mode_seen="$(grep -o '"mode": "[^"]*"' "$dir"/*.json 2>/dev/null | head -1)"
    if [[ -n "$png" ]]; then
      printf '%s\t%s\tPASS\t%s | %s\n' "$app" "$mode" "$mode_seen" "$png" >> "$REPORT_TSV"
      log "PASS $app / $mode ($png)"
    else
      printf '%s\t%s\tFAIL\t无 PNG 产物\n' "$app" "$mode" >> "$REPORT_TSV"
      log "FAIL $app / $mode (无 PNG)"
    fi
  else
    # GPU 用例无 adapter：明确 skip，不算通过也不算失败。
    if echo "$out" | grep -q "无 GPU adapter\|no GPU adapter"; then
      printf '%s\t%s\tSKIP\t无 GPU adapter（不回退 CPU）\n' "$app" "$mode" >> "$REPORT_TSV"
      log "SKIP $app / $mode (无 GPU adapter)"
    else
      printf '%s\t%s\tFAIL\t%s\n' "$app" "$mode" "$(echo "$out" | tail -2 | tr '\n' ' ')" >> "$REPORT_TSV"
      log "FAIL $app / $mode"
      echo "$out" | tail -15
    fi
  fi
}

log "编译真实应用..."
(cd "$ROOT/examples/desktop-demo" && go build -o "$OUT/.desktop-demo" .) || { echo "desktop-demo 编译失败" >&2; exit 1; }
(cd "$ROOT/cmd/gox-idea" && go build -o "$OUT/.gox-idea" .) || { echo "gox-idea 编译失败" >&2; exit 1; }

log "=== CPU Offscreen (cpu-raster) ==="
run_case desktop-demo cpu-raster "$OUT/.desktop-demo" -offscreen -out "$OUT/desktop-demo-cpu-raster"
run_case gox-idea      cpu-raster "$OUT/.gox-idea"      -offscreen -out "$OUT/gox-idea-cpu-raster"

log "=== GPU Offscreen (gpu-offscreen) ==="
run_case gox-idea      gpu-offscreen "$OUT/.gox-idea" -offscreen -gpu -out "$OUT/gox-idea-gpu-offscreen"

# 生成 JSON 报告。
python3 - "$REPORT_TSV" "$OUT/offscreen-report.json" <<'PY'
import json, sys, collections
tsv, out = sys.argv[1], sys.argv[2]
cases = []
for line in open(tsv, encoding="utf-8"):
    parts = line.rstrip("\n").split("\t", 3)
    if len(parts) < 3: continue
    cases.append({"app": parts[0], "mode": parts[1], "status": parts[2], "detail": parts[3] if len(parts) > 3 else ""})
summary = collections.Counter(c["status"] for c in cases)
report = {
    "suite": "gx-offscreen-regression",
    "cases": cases,
    "summary": dict(summary),
    "passed": summary.get("PASS", 0),
    "failed": summary.get("FAIL", 0),
    "skipped": summary.get("SKIP", 0),
    "ok": summary.get("FAIL", 0) == 0,
    "notes": [
        "CPU(cpu-raster) 与 GPU(gpu-offscreen) 分别执行，不相互替代：CPU 通过不代表 GPU 正确",
        "gox-term 为 bubbletea 终端 TUI，非 GX 场景树应用，明确排除 Offscreen",
    ],
}
with open(out, "w", encoding="utf-8") as f:
    json.dump(report, f, ensure_ascii=False, indent=2)
print(json.dumps(report["summary"], ensure_ascii=False))
PY

rm -f "$REPORT_TSV" "$OUT/.desktop-demo" "$OUT/.gox-idea"
log "报告: $OUT/offscreen-report.json"
if python3 -c "import json,sys; sys.exit(0 if json.load(open('$OUT/offscreen-report.json'))['ok'] else 1)"; then
  exit 0
else
  log "存在失败用例"
  exit 1
fi
