#!/usr/bin/env bash
# 全 module 单测统一入口：补齐 CI 里 `go test ./...` 的覆盖盲区。
#
# 背景：仓库是 go.work 多 module 结构，`go test ./...` 从仓库根跑只会覆盖
# 主 module，examples/playground、cmd/gox-tui、cmd/gox-term、cmd/gox-idea、
# backend/* 这些嵌套 module 的包根本不会被 `./...` 匹配到。本脚本自动发现
# go.work 里所有含 _test.go 的 module，逐个 cd 进去跑 go test ./...。
#
# 用法：
#   bash scripts/e2e/run_all_module_tests.sh
#   GOX_REQUIRE_GPU_OFFSCREEN=1 bash scripts/e2e/run_all_module_tests.sh   # 严格模式
# 退出码（架构整改阶段 2）：
#   默认：任一 FAIL 返回 1，否则 0（SKIP 不等同 PASS，单独计数与报告）。
#   严格模式（GOX_REQUIRE_GPU_OFFSCREEN=1）：出现任何 SKIP/UNSUPPORTED/NOT_RUN
#   也返回 1——禁止"全部跳过但显示成功"（P0-4）。
# 结构化报告：GOX_REPORT_JSON=<path> 时输出五态 JSON 报告。
set -u

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$REPO_ROOT"

# 本仓只入库 GX 源码，编译产物 .go 不入库（见 .gitignore）。全新 clone 后
# 源码树没有这些产物，直接 go test/build 会因缺产物符号（ui.editorState、
# New_store 等）失败。跑测试前先重建产物——本脚本是 CI 各 module 单测与
# 后续构建步骤的统一前置入口，在此重建可覆盖 test job 全流程。
# 重建失败应让整个门禁失败，故不加 `|| true`。
if [ -f "$REPO_ROOT/scripts/rebuild_generated.sh" ]; then
  bash "$REPO_ROOT/scripts/rebuild_generated.sh"
fi

# 从 go.work 的 use (...) 块解析 module 路径（去行首空白 + ./ 前缀）。
MODULES=$(awk '/^use[[:space:]]*\(/{f=1;next} f&&/^\)/{f=0} f{gsub(/^[[:space:]]+/,"");gsub(/^\.\//,"");if(length($0))print}' go.work)

PASS=0
FAIL=0
SKIP=0
UNSUPPORTED=0
NOT_RUN=0
FAILED=""
SKIPPED=""
# 五态报告行：module|status|reason
REPORT_LINES=""
STRICT="${GOX_REQUIRE_GPU_OFFSCREEN:-0}"
case "$(printf '%s' "$STRICT" | tr '[:upper:]' '[:lower:]')" in
  1|true|yes) STRICT=1 ;;
  *) STRICT=0 ;;
esac

# record <module> <status> <reason>：统一记账 + 严格模式判定。
record() {
  local mod="$1" status="$2" reason="$3"
  REPORT_LINES="${REPORT_LINES}${mod}|${status}|${reason}\n"
  case "$status" in
    PASS) PASS=$((PASS+1)) ;;
    FAIL) FAIL=$((FAIL+1)); FAILED="$FAILED $mod" ;;
    SKIP) SKIP=$((SKIP+1)); SKIPPED="$SKIPPED $mod";
          if [ "$STRICT" = "1" ]; then FAIL=$((FAIL+1)); FAILED="$FAILED $mod(strict-skip)"; fi ;;
    UNSUPPORTED) UNSUPPORTED=$((UNSUPPORTED+1));
          if [ "$STRICT" = "1" ]; then FAIL=$((FAIL+1)); FAILED="$FAILED $mod(strict-unsupported)"; fi ;;
    NOT_RUN) NOT_RUN=$((NOT_RUN+1)) ;;
  esac
}

for m in $MODULES; do
  # 只跑含测试文件的 module，空 module 跳过以免噪声。
  n=$(find "$m" -name '*_test.go' -not -path '*/.git/*' 2>/dev/null | wc -l)
  [ "$n" -eq 0 ] && continue

  # 可选后端：Rust 静态库未编译时跳过（需 cargo 预编译 libgxbackend_rust，
  # 否则链接期报 cannot find -lgxbackend_rust）。CI 没装 cargo 时不应卡住全链路。
  if [ "$m" = "../gox-backend/rust/go" ] && \
     ! ls ../gox-backend/rust/rust/target/release/libgxbackend_rust.* >/dev/null 2>&1; then
    echo ""
    echo "================ module: $m —— SKIP（Rust 静态库未编译） ================"
    record "$m" SKIP "Rust 静态库未编译"
    continue
  fi

  # GUI 模块：桌面 cgo 依赖（go-gl/glfw 要 X11 头文件、go-gl/gl 要 pkg-config gl、
  # x/mobile 要 GLES3 头文件）。精简环境（CI runner 默认无这些 dev 包）下
  # 连编译期都过不去，跳过而不是误报构建失败——装好依赖的环境仍然全跑。
  if [ "$m" = "examples/playground" ] || [ "$m" = "cmd/gox-idea" ]; then
    missing=""
    [ -f /usr/include/X11/Xlib.h ] || missing="$missing libx11-dev"
    # GLFW 还依赖 X11 扩展头文件（Xcursor/Xrandr/Xinerama/Xi），
    # 只装 libx11-dev 会在编译 glfw 时报 Xcursor.h 缺失。
    [ -f /usr/include/X11/Xcursor/Xcursor.h ] || missing="$missing libxcursor-dev"
    [ -f /usr/include/X11/extensions/Xrandr.h ] || missing="$missing libxrandr-dev"
    [ -f /usr/include/X11/extensions/XInput2.h ] || missing="$missing libxi-dev"
    [ -f /usr/include/GLES3/gl3.h ] || missing="$missing libgles2-mesa-dev"
    pkg-config --exists gl 2>/dev/null || missing="$missing libgl-dev/pkg-config"
    if [ -n "$missing" ]; then
      echo ""
      echo "================ module: $m —— UNSUPPORTED（缺 GUI 编译依赖:$missing，apt 安装后全跑） ================"
      record "$m" UNSUPPORTED "缺 GUI 编译依赖:$missing"
      continue
    fi
  fi

  # 拆仓后根 module（.）不再承载 Go 包，go list ./... 为空时 go test ./...
  # 会报 matched no packages 并 exit 1；任何无包 module 都按 SKIP 处理。
  if [ -z "$(cd "$m" && go list ./... 2>/dev/null)" ]; then
    echo ""
    echo "================ module: $m —— NOT_RUN（module 内无 Go 包，拆仓后常见） ================"
    record "$m" NOT_RUN "module 内无 Go 包"
    continue
  fi

  echo ""
  echo "================ module: $m （$n 个测试文件） ================"
  if (cd "$m" && go test ./... -count=1); then
    echo ">>> $m : PASS"; record "$m" PASS ""
  else
    echo ">>> $m : FAIL"; record "$m" FAIL "go test 非零退出"
  fi
done

echo ""
echo "================ module 测试汇总（五态） ================"
echo "PASS=$PASS FAIL=$FAIL SKIP=$SKIP UNSUPPORTED=$UNSUPPORTED NOT_RUN=$NOT_RUN"
echo "严格模式=$STRICT${FAILED:+ ; 失败:$FAILED}${SKIPPED:+ ; 跳过:$SKIPPED}"

# 结构化报告（GOX_REPORT_JSON）：机器可读的五态明细。
if [ -n "${GOX_REPORT_JSON:-}" ]; then
  {
    echo "{"
    echo "  \"strict\": $STRICT,"
    echo "  \"summary\": {\"pass\": $PASS, \"fail\": $FAIL, \"skip\": $SKIP, \"unsupported\": $UNSUPPORTED, \"not_run\": $NOT_RUN},"
    echo "  \"modules\": ["
    first=1
    # 逐行解析 record 累积的 module|status|reason。
    printf '%b' "$REPORT_LINES" | while IFS='|' read -r mod status reason; do
      [ -z "$mod" ] && continue
      [ "$first" -eq 0 ] && echo "," || first=0
      printf '    {"module":"%s","status":"%s","reason":"%s"}' "$mod" "$status" "$reason"
    done
    echo ""
    echo "  ]"
    echo "}"
  } > "$GOX_REPORT_JSON" 2>/dev/null || true
  echo "报告已写入: $GOX_REPORT_JSON"
fi

# 兜底门禁：测试数为 0 也是失败（防止"啥也没跑却成功"）。
TOTAL=$((PASS+FAIL+SKIP+UNSUPPORTED+NOT_RUN))
if [ "$TOTAL" -eq 0 ]; then
  echo "ERROR: 没有任何 module 被测试（总数=0）"
  exit 1
fi
[ "$FAIL" -eq 0 ]
