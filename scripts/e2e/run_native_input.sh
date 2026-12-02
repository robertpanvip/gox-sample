#!/usr/bin/env bash
# L4 原生输入链路验证（架构整改阶段 8 / P0-5）。
#
# 验证三件事，全部诚实：
#   1. rust/go 能力声明：NativeInputDriver=native-translation，GPUProbeDriver 仍 synthetic-tree；
#   2. 真实 GPU 端到端：物理坐标 → Rust 命中 → InputEvent → postEvent → dispatcher → signal 更新；
#   3. conformance 输入链路对比：synthetic-tree 不得冒充 native（纯逻辑单测）。
#
# 五态退出语义：任一 FAIL → 退出码 1；否则 0。
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1

PASS=0; FAIL=0
record() {
  if [ "$2" = "PASS" ]; then PASS=$((PASS+1)); else FAIL=$((FAIL+1)); fi
  printf '  [%-5s] %s %s\n' "$2" "$1" "$3"
}

echo "===== L4 原生输入链路验证 ====="

echo "-- 1. rust/go 能力声明单测 --"
if (cd ../gox-backend/rust/go && go test ./ -run TestNativeInputCapabilities -count=1 >/dev/null 2>&1); then
  record "capabilities/原生声明" PASS ""
else
  record "capabilities/原生声明" FAIL "单测失败"
fi

echo "-- 2. 真实 GPU 端到端（原生输入链路）--"
if (cd ../gox-backend/rust/go && go test -tags e2e_gpu -run TestNativeInputE2E -count=1 -v ./ >/tmp/gox-native-e2e.log 2>&1); then
  detail=$(grep "原生输入链路生效" /tmp/gox-native-e2e.log | sed 's/.*原生输入链路生效：//')
  record "e2e/原生输入 signal 更新" PASS "$detail"
else
  record "e2e/原生输入 signal 更新" FAIL "见 /tmp/gox-native-e2e.log"
  tail -10 /tmp/gox-native-e2e.log
fi

echo "-- 3. conformance 输入链路诚实性单测 --"
if (cd ../gox-core && go test ./runtime/probe/ -run TestCompareInputPath -count=1 >/dev/null 2>&1); then
  record "conformance/不冒充 native" PASS ""
else
  record "conformance/不冒充 native" FAIL "单测失败"
fi

echo "-- 4. 真实应用 × gpu-native 矩阵 --"
PROBE_BIN="${GOX_PROBE_BIN:-.gox-probe-stage3}"
go build -o "$PROBE_BIN" ./cmd/gox-probe/ || exit 1
for app in dashboard filemanager playground; do
  "$PROBE_BIN" apps run -app "$app" -backend gpu-native -script "testdata/apps/$app.flow.json" -out "/tmp/l4-$app.json" >/dev/null 2>&1
  st=$(python3 -c "import json;d=json.load(open('/tmp/l4-$app.json'));print(d['status']+'/'+str(d.get('asserts_ok'))+'/'+str(d.get('capabilities',{}).get('input_path')))" 2>/dev/null || echo ERR)
  if [ "$st" = "PASS/True/native-translation" ]; then
    record "apps/$app/gpu-native" PASS ""
  else
    record "apps/$app/gpu-native" FAIL "$st"
  fi
done

echo ""
echo "PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
