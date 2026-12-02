#!/usr/bin/env bash
# 阶段 3「真实应用自动化」统一验证入口。
#
# 用 gox-probe apps run 运行真实 GX 应用（非声明式假树）：
#   - 应用从 probe 全局注册表读取（gox-probe apps）
#   - 交互/断言来自 testdata/apps/*.flow.json（结构化、跨后端复用）
#   - backend 只使用声明了 AppDriver 的后端；未实现的记 UNSUPPORTED，
#     不降级为声明式 Scene，也不把 Skip 当 Pass。
#
# 用法：
#   bash scripts/e2e/run_app_automation.sh
#   GOX_REPORT_JSON=/tmp/apps.json bash scripts/e2e/run_app_automation.sh
# 退出码：任一 FAIL 返回 1，否则 0（UNSUPPORTED/SKIP 单独计数，不冒充成功）。
set -u

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

PROBE_BIN="${GOX_PROBE_BIN:-$REPO_ROOT/.gox-probe-stage3}"
go build -o "$PROBE_BIN" ./cmd/gox-probe/ || exit 1

# 应用 × 脚本 × 后端矩阵（阶段 8：纳入 gpu-native 原生输入链路）。
# 后端：gpu(synthetic-tree) / skia / web(dom-mirror) / gpu-native(native-translation)。
# 同一脚本跨后端复用；gpu-native 走坐标→Rust命中→InputEvent→Host分发完整链路，
# 与 gpu 的 synthetic-tree 形成对照——两者断言一致即证明原生链路行为等价。
# Web 无像素：脚本请求的截图按 Capabilities 诚实跳过（screenshot_skipped=true）。
CASES="
dashboard|gpu|testdata/apps/dashboard.flow.json
dashboard|skia|testdata/apps/dashboard.flow.json
dashboard|web|testdata/apps/dashboard.flow.json
dashboard|gpu-native|testdata/apps/dashboard.flow.json
filemanager|gpu|testdata/apps/filemanager.flow.json
filemanager|web|testdata/apps/filemanager.flow.json
filemanager|gpu-native|testdata/apps/filemanager.flow.json
playground|gpu|testdata/apps/playground.flow.json
playground|web|testdata/apps/playground.flow.json
playground|gpu-native|testdata/apps/playground.flow.json
"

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

while IFS='|' read -r app backend script; do
  [ -z "$app" ] && continue
  name="$app/$backend"
  echo ""
  echo "============ app-run: $name ($script) ============"
  result="/tmp/gox-app-$(echo "$name" | tr '/' '-').json"
  "$PROBE_BIN" apps run -app "$app" -backend "$backend" -script "$script" -out "$result" >/tmp/gox-app-run.out 2>/tmp/gox-app-run.err
  rc=$?
  if [ "$rc" -ne 0 ]; then
    echo ">>> $name : FAIL (probe 非零退出)"
    record "$name" FAIL "probe exit=$rc"
    continue
  fi
  status=$(python3 -c "import json;print(json.load(open('$result')).get('status','FAIL'))" 2>/dev/null || echo FAIL)
  asserts=$(python3 -c "import json;d=json.load(open('$result'));print(d.get('asserts_ok',False))" 2>/dev/null || echo False)
  err=$(python3 -c "import json;print(json.load(open('$result')).get('error',''))" 2>/dev/null || echo "")
  echo "status=$status asserts_ok=$asserts real_app=$(python3 -c "import json;print(json.load(open('$result')).get('real_app',False))" 2>/dev/null)"
  case "$status" in
    PASS)
      if [ "$asserts" = "True" ]; then
        echo ">>> $name : PASS"; record "$name" PASS ""
      else
        echo ">>> $name : FAIL (断言未通过)"; record "$name" FAIL "asserts_ok=$asserts"
      fi ;;
    UNSUPPORTED)
      echo ">>> $name : UNSUPPORTED ($err)"; record "$name" UNSUPPORTED "$err" ;;
    *)
      echo ">>> $name : FAIL ($err)"; record "$name" FAIL "$err" ;;
  esac
done <<< "$CASES"

echo ""
echo "================ 真实应用自动化汇总（五态） ================"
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
