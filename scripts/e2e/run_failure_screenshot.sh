#!/usr/bin/env bash
# 失败现场截图自动化验证（阶段 7）。
#
# 验证三件事，全部诚实：
#   1. core 决策函数单测：支持→真实落盘+哈希 / 不支持→Skip / 写失败→error；
#   2. CLI fuzzFail 单测：支持→PNG 落盘且 manifest 填好 / 不支持→无 PNG+Skip；
#   3. 真实 GPU 端到端（e2e_gpu tag）：加载 dashboard 到 GPU 离屏，
#      注入失败后 fuzzFail 补拍到 20653 字节真实 PNG，校验魔数+SHA256。
#
# 五态退出语义：任一 FAIL → 退出码 1；否则 0。
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1

PASS=0; FAIL=0
record() { # $1=case $2=status $3=detail
  if [ "$2" = "PASS" ]; then PASS=$((PASS+1)); else FAIL=$((FAIL+1)); fi
  printf '  [%-5s] %s %s\n' "$2" "$1" "$3"
}

echo "===== 失败现场截图自动化验证 ====="

echo "-- 1. core probe 截图决策单测 --"
if (cd ../gox-core && go test ./runtime/probe/ -run TestCaptureFailureScreenshotHonesty -count=1 >/dev/null 2>&1); then
  record "core/CaptureFailureScreenshot 三态诚实" PASS ""
else
  record "core/CaptureFailureScreenshot 三态诚实" FAIL "单测失败"
fi

echo "-- 2. CLI fuzzFail 单测 --"
if go test ./cmd/gox-probe/ -run TestFuzzFailScreenshot -count=1 >/dev/null 2>&1; then
  record "cli/fuzzFail 三条截图路径" PASS ""
else
  record "cli/fuzzFail 三条截图路径" FAIL "单测失败"
fi

echo "-- 3. 真实 GPU 端到端（补拍真实像素）--"
if go test -tags e2e_gpu -run TestE2EFuzzScreenshotRealGPU -count=1 -v ./cmd/gox-probe/ >/tmp/gox-shot-e2e.log 2>&1; then
  detail=$(grep "真实 GPU 端到端" /tmp/gox-shot-e2e.log | sed 's/.*真实 GPU 端到端：//')
  record "e2e/真实 GPU 失败现场 PNG" PASS "$detail"
else
  record "e2e/真实 GPU 失败现场 PNG" FAIL "见 /tmp/gox-shot-e2e.log"
  tail -10 /tmp/gox-shot-e2e.log
fi

echo ""
echo "PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
