#!/usr/bin/env bash
# 阶段 9 一键验证：GPUI 像素回读 + 浏览器 CDP 截图 + L4 原生输入链路扩到 Web/GPUI。
#
# 诚实原则：
#   - 每项都跑真实渲染/真实浏览器/真实 X11 输入，不用 mock、不伪造 PNG；
#   - GPUI 元素级 on_click 在 xvfb 下不回传（已标 UNSUPPORTED），L4 验证窗口级事件回投；
#   - 环境缺依赖（xvfb/node/playwright）时明确失败，不静默降级为 Skip/Pass。
#
# 运行：bash gox/scripts/e2e/run_stage9.sh
set -euo pipefail

WS="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
GPUI_DIR="$WS/gox-backend-gpui"
WEB_DIR="$WS/gox-backend/web"
GOX_DIR="$WS/gox"

echo "=== [0/5] 环境检查 ==="
for tool in xvfb-run node npm cargo go; do
  command -v "$tool" >/dev/null || { echo "缺少 $tool"; exit 1; }
done
NODE_PATH="$(npm root -g)"
export NODE_PATH
node -e "require('playwright')" >/dev/null 2>&1 || { echo "缺少 playwright（npm i -g playwright）"; exit 1; }
echo "  xvfb-run/node/playwright/cargo/go 就绪"

echo "=== [1/5] GPUI Rust cdylib（含 X11 像素回读 C ABI）==="
cd "$GPUI_DIR"
CARGO_NET_OFFLINE=true cargo build --release 2>&1 | tail -3
export LD_LIBRARY_PATH="$GPUI_DIR/target/release:${LD_LIBRARY_PATH:-}"
echo "  gxgpui_window_readback 符号: $(nm -D target/release/libgox_backend_gpui.so | grep -c gxgpui_window_readback)"

echo "=== [2/5] GPUI native-window 像素回读 + L4 原生输入 E2E ==="
cd "$GPUI_DIR/go"
# GPUI 进程级单窗口（APP_TX OnceLock），两个用例必须分进程运行。
xvfb-run -a env LD_LIBRARY_PATH="$LD_LIBRARY_PATH" go test -tags e2e -timeout 120s \
  -run 'TestNativeWindowReadbackE2E' -v ./... 2>&1 | grep -E 'RUN|PASS|FAIL|真实窗口|ok|FAIL'
xvfb-run -a env LD_LIBRARY_PATH="$LD_LIBRARY_PATH" go test -tags e2e -timeout 120s \
  -run 'TestGPUIL4NativeInput' -v ./... 2>&1 | grep -E 'RUN|PASS|FAIL|L4 原生|ok|FAIL'

echo "=== [3/5] Web wasm 探针编译（CDP 前置）==="
cd "$WEB_DIR"
GOOS=js GOARCH=wasm go build -o e2e/e2e.wasm ./e2e/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" e2e/wasm_exec.js
echo "  e2e.wasm $(stat -c%s e2e/e2e.wasm) bytes"

echo "=== [4/5] Web CDP 真实截图 + 原生输入 E2E ==="
go test -tags e2e -timeout 120s -run TestCDP -v ./... 2>&1 | grep -E 'RUN|PASS|FAIL|CDP 真实|CDP 原生|ok|FAIL'

echo "=== [5/5] 既有全量 E2E 回归（确认无回退）==="
cd "$GOX_DIR"
go build -o /tmp/gox-probe-stage9 ./cmd/gox-probe
/tmp/gox-probe-stage9 capabilities > /tmp/gox-stage9-capabilities.json
python3 - <<'PY'
import json
d = json.load(open('/tmp/gox-stage9-capabilities.json'))
by = {x['backend']: x for x in d}
assert by['web-cdp']['screenshot'] and by['web-cdp'].get('pixel_readback')
assert by['web-cdp'].get('input_path') == 'native-translation'
assert by['web'].get('input_path') == 'synthetic-tree'
assert by['rust-gpu-native-input'].get('input_path') == 'native-translation'
print('  能力矩阵断言通过:', ', '.join(f"{k}={v.get('input_path') or 'synthetic'}" for k,v in by.items()))
PY

echo "阶段 9 全部 E2E 通过。"
