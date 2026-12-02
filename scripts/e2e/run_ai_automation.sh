#!/usr/bin/env bash
# 阶段 5「AI 自动化测试」统一验证入口。
#
# 覆盖：
#   - fuzz run：固定种子随机交互，同 seed 两次动作序列必须一致（可复现）；
#   - stress run：长稳/压力，产出资源增长曲线与阈值判定；
#   - report export：统一 report/ 结构，UNSUPPORTED 不聚合为 Pass。
#
# 用法：
#   bash scripts/e2e/run_ai_automation.sh
#   GOX_REPORT_JSON=/tmp/ai.json bash scripts/e2e/run_ai_automation.sh
# 退出码：任一 FAIL 返回 1，否则 0（UNSUPPORTED/SKIP 单独计数，不冒充成功）。
set -u

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

PROBE_BIN="${GOX_PROBE_BIN:-$REPO_ROOT/.gox-probe-stage5}"
go build -o "$PROBE_BIN" ./cmd/gox-probe/ || exit 1

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

PASS=0; FAIL=0; SKIP=0; UNSUPPORTED=0; NOT_RUN=0
REPORT_LINES=""; FAILED=""
record() {
  local mod="$1" status="$2" reason="$3"
  REPORT_LINES="${REPORT_LINES}${mod}|${status}|${reason}\n"
  case "$status" in
    PASS) PASS=$((PASS+1)) ;;
    FAIL) FAIL=$((FAIL+1)); FAILED="$FAILED $mod" ;;
    SKIP) SKIP=$((SKIP+1)) ;;
    UNSUPPORTED) UNSUPPORTED=$((UNSUPPORTED+1)) ;;
    NOT_RUN) NOT_RUN=$((NOT_RUN+1)) ;;
  esac
}
status_of() { python3 -c "import json;print(json.load(open('$1')).get('status','FAIL'))" 2>/dev/null || echo FAIL; }

echo "============ fuzz: 固定种子可复现 ============"
"$PROBE_BIN" fuzz run -app dashboard -backend gpu -seed 42 -steps 12 \
  -report "$WORK/report/fuzz" -out "$WORK/fuzz1.json" >/dev/null 2>"$WORK/fuzz1.err"
fz1=$(status_of "$WORK/fuzz1.json")
echo "fuzz/dashboard/gpu 首次 status=$fz1"
[ "$fz1" = "PASS" ] && record "fuzz/dashboard/gpu" PASS "" || record "fuzz/dashboard/gpu" FAIL "$(cat "$WORK/fuzz1.err" | tail -1)"

"$PROBE_BIN" fuzz run -app dashboard -backend gpu -seed 42 -steps 12 -out "$WORK/fuzz2.json" >/dev/null 2>&1
same=$(python3 -c "import json;a=json.load(open('$WORK/fuzz1.json'));b=json.load(open('$WORK/fuzz2.json'));print('True' if a.get('actions')==b.get('actions') else 'False')" 2>/dev/null || echo False)
echo "固定种子动作序列一致=$same"
[ "$same" = "True" ] && record "fuzz/reproducibility" PASS "" || record "fuzz/reproducibility" FAIL "同 seed 序列不一致"

echo ""
echo "============ stress: 长稳增长曲线 ============"
"$PROBE_BIN" stress run -app dashboard -backend gpu -rounds 15 -actions-per-round 3 \
  -min-samples 10 -out "$WORK/stress.json" >/dev/null 2>"$WORK/stress.err"
st=$(status_of "$WORK/stress.json")
samples=$(python3 -c "import json;print(json.load(open('$WORK/stress.json')).get('verdict',{}).get('samples',0))" 2>/dev/null || echo 0)
echo "stress/dashboard/gpu status=$st samples=$samples"
[ "$st" = "PASS" ] && [ "$samples" -ge 10 ] && record "stress/dashboard/gpu" PASS "" || record "stress/dashboard/gpu" FAIL "$(tail -1 "$WORK/stress.err")"

echo ""
echo "============ report: 五态聚合（UNSUPPORTED 不并入 Pass） ============"
# Web 已实现 AppDriver（阶段 6），apps run 现为真实 PASS；用 Web 的真实能力声明
# 生成一个 L3 视觉 UNSUPPORTED fixture（Web 无像素回读，视觉对比天然不可判定），
# 验证 report 聚合不会把 UNSUPPORTED 当成 Pass。fixture 内容来自 capabilities 实测。
"$PROBE_BIN" capabilities >"$WORK/caps.json" 2>/dev/null
python3 -c "
import json
caps=json.load(open('$WORK/caps.json'))
web=[c for c in caps if c.get('backend')=='web']
assert web and not web[0].get('pixel_readback',False) and not web[0].get('readback',False), 'web 必须诚实声明无像素回读'
json.dump({'status':'UNSUPPORTED','backend':'web','reason':'L3 视觉对比：Web 无像素回读，不可判定','declared_unsupported':web[0].get('unsupported',[])},open('$WORK/web-visual.json','w'))
" 2>/dev/null
webok=$?
[ "$webok" -eq 0 ] && record "caps/web-honesty" PASS "" || record "caps/web-honesty" FAIL "web capabilities 未诚实声明无回读"

"$PROBE_BIN" report export \
  -in "$WORK/fuzz1.json" -case fuzz=dashboard/gpu \
  -in "$WORK/stress.json" -case stress=dashboard/gpu \
  -in "$WORK/web-visual.json" -case visual=web/gpu \
  -title "阶段5 AI 自动化报告" -out "$WORK/report" >/dev/null 2>"$WORK/report.err"
overall=$(python3 -c "import json;print(json.load(open('$WORK/report/summary.json'))['summary']['overall'])" 2>/dev/null || echo FAIL)
echo "web 视觉 UNSUPPORTED fixture; report overall=$overall"
[ "$overall" = "UNSUPPORTED" ] && record "report/aggregation" PASS "" || record "report/aggregation" FAIL "overall=$overall（应为 UNSUPPORTED，不并入 Pass）"

[ -f "$WORK/report/summary.json" ] && [ -f "$WORK/report/summary.html" ] \
  && record "report/structure" PASS "" || record "report/structure" FAIL "summary 文件缺失"

echo ""
echo "================ AI 自动化汇总（五态） ================"
echo "PASS=$PASS FAIL=$FAIL SKIP=$SKIP UNSUPPORTED=$UNSUPPORTED NOT_RUN=$NOT_RUN"
echo "失败:${FAILED:- 无}"

if [ -n "${GOX_REPORT_JSON:-}" ]; then
  {
    echo "{"
    echo "  \"summary\": {\"pass\": $PASS, \"fail\": $FAIL, \"skip\": $SKIP, \"unsupported\": $UNSUPPORTED, \"not_run\": $NOT_RUN},"
    echo "  \"cases\": ["
    first=1
    printf '%b' "$REPORT_LINES" | while IFS='|' read -r mod status reason; do
      [ -z "$mod" ] && continue
      [ "$first" -eq 0 ] && echo "," || first=0
      reason_esc=$(printf '%s' "$reason" | sed 's/"/\\"/g')
      printf '    {"case":"%s","status":"%s","reason":"%s"}' "$mod" "$status" "$reason_esc"
    done
    echo ""
    echo "  ]"
    echo "}"
  } > "$GOX_REPORT_JSON"
  echo "结构化报告: $GOX_REPORT_JSON"
fi

[ "$FAIL" -eq 0 ] || exit 1
exit 0
