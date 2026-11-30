#!/usr/bin/env bash
# GX Offscreen 回归（P0/P1 基础设施 + 真实 app 断言套件）。
#
# 在无显示器/CI 环境跑真实 GX 应用（desktop-demo / gox-idea）的
# CPU + GPU 两种离屏模式。与旧版「只检查 PNG 文件存在」不同，本版：
#   1. 跑 gox-idea 与 desktop-demo 两个真实 app 的 probe 断言套件（文本锚点 /
#      布局 / Trace 文字绘制 / 固定时钟 Golden Diff / CPU-GPU 文本一致性 /
#      严格交互因果：点左侧→右侧精确联动 / 代码区滚动→切换→再滚动的
#      多步场景（每步精确断言页面结构））——真正能抓住丢字、节点缺失、
#      布局崩溃、非确定性、交互链路断裂、滚动位置残留、状态栏/面包屑陈旧；
#   2. 仍产出截图与结构化诊断供人工查看；
#   3. CPU 与 GPU 分别报告，无 GPU adapter 时 GPU 明确 skip（不回退 CPU）。
#
# 用法：
#   XDG_RUNTIME_DIR=/tmp/runtime-root ./scripts/offscreen-regression.sh [输出目录]
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/_offscreen-report}"
mkdir -p "$OUT"

export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/tmp/runtime-root}"
mkdir -p "$XDG_RUNTIME_DIR"

REPORT_TSV="$OUT/.cases.tsv"
: > "$REPORT_TSV"

log() { printf '[offscreen] %s\n' "$*"; }

record() { # app mode status detail
  printf '%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" >> "$REPORT_TSV"
}

# ---- 1. 真实 app 的 probe 断言套件（核心判据）----
run_assert_suite() { # app pkg test-regex
  local app="$1" pkg="$2" regex="$3"
  local logfile="$OUT/probe-assertions-$app.log"
  log "=== probe 断言套件（真实 $app app）==="
  (cd "$ROOT" && XDG_RUNTIME_DIR="$XDG_RUNTIME_DIR" \
     go test "$pkg" -run "$regex" -v -count=1) > "$logfile" 2>&1
  local rc=$?
  local pass_n
  pass_n="$(grep -c '^--- PASS' "$logfile")"
  if [[ $rc -eq 0 ]]; then
    record "$app" probe-assertions PASS "all ${pass_n} cases passed"
    log "PASS $app probe 断言套件 (${pass_n} 用例)"
  else
    record "$app" probe-assertions FAIL "$(grep '^--- FAIL' "$logfile" | head -3 | tr '\n' ' ')"
    log "FAIL $app probe 断言套件，失败项："
    grep '^--- FAIL\|offscreen_probe_test.go:' "$logfile" | head -20
  fi
}
# 两 app 均含：首屏渲染断言 + 严格交互因果断言（跨区联动），用位置化文本断言。
run_assert_suite gox-idea      ./cmd/gox-idea/         'TestIdeaOffscreen|TestIdeaInteraction|TestScenario|TestPopoverPosition|TestPopoverSurviveFullRebuild'
run_assert_suite idea-ui        ./cmd/gox-idea/ui/      'TestProjectTreeHighlightFollowsSelection|TestMenuTriggerHighlightFollowsOpen|TestMemoryIndicatorFollowsMemStats'
run_assert_suite playground-ui ./examples/playground/ui/ 'TestStatusTextFollowsEditor|TestPreviewTitleFollowsSample|TestSampleRowHighlightFollowsSelection'
run_assert_suite core-scroll    github.com/robertpanvip/gox-core/widgets 'TestScrollTopClampWhenViewportGrows|TestScrollTopClampWhenLinesDeleted'
run_assert_suite desktop-demo  ./examples/desktop-demo/ 'TestPulseOffscreen|TestPulseInteraction'

# ---- 2. 保留截图产物（供人工查看 + 与旧报告兼容）----
log "=== 离屏截图产物 ==="
log "编译真实应用..."
(cd "$ROOT/examples/desktop-demo" && go build -o "$OUT/.desktop-demo" .) || { echo "desktop-demo 编译失败" >&2; exit 1; }
(cd "$ROOT/cmd/gox-idea" && go build -o "$OUT/.gox-idea" .) || { echo "gox-idea 编译失败" >&2; exit 1; }

run_capture() {
  local app="$1" mode="$2"; shift 2
  local dir="$OUT/$app-$mode"
  mkdir -p "$dir"
  log "CAPTURE $app / $mode"
  local out
  if out="$("$@" 2>&1)"; then
    local png sha
    png="$(find "$dir" -name '*.png' -print -quit)"
    sha="$(python3 -c "import json,glob,sys; fs=glob.glob('$dir/*.json'); print(json.load(open(fs[0])).get('sha256','') if fs else '')" 2>/dev/null)"
    if [[ -n "$png" ]]; then
      record "$app" "$mode" PASS "$sha | $png"
      log "PASS $app / $mode ($png)"
    else
      record "$app" "$mode" FAIL "无 PNG 产物"
      log "FAIL $app / $mode (无 PNG)"
    fi
  else
    if echo "$out" | grep -q "无 GPU adapter\|no GPU adapter"; then
      record "$app" "$mode" SKIP "无 GPU adapter（不回退 CPU）"
      log "SKIP $app / $mode (无 GPU adapter)"
    else
      record "$app" "$mode" FAIL "$(echo "$out" | tail -2 | tr '\n' ' ')"
      log "FAIL $app / $mode"
      echo "$out" | tail -15
    fi
  fi
}

run_capture desktop-demo cpu-raster "$OUT/.desktop-demo" -offscreen -out "$OUT/desktop-demo-cpu-raster"
run_capture gox-idea      cpu-raster "$OUT/.gox-idea"      -offscreen -out "$OUT/gox-idea-cpu-raster"
run_capture gox-idea      gpu-offscreen "$OUT/.gox-idea"   -offscreen -gpu -out "$OUT/gox-idea-gpu-offscreen"

# ---- 3. 生成 JSON 报告 ----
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
        "probe-assertions 用例是核心判据：文本锚点/布局/Trace 文字绘制/Golden Diff/CPU-GPU 一致性，能抓丢字等真实缺陷",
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
