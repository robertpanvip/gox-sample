#!/usr/bin/env bash
# 在真实桌面窗口（Xvfb + Rust/winit 后端）里录制 gxrouter 淡入转场。
# 应用启动后每 4s 切一页、转场 2.4s；本脚本连拍并裁出窗口区域。
set -uo pipefail

BIN="${1:-/tmp/gox-router-desktop}"
OUT="/workspace/desktop-transition-frames"
DISP=":142"
XPID=""
APID=""

cleanup() {
  [ -n "${APID:-}" ] && kill "$APID" 2>/dev/null
  [ -n "${XPID:-}" ] && kill "$XPID" 2>/dev/null
}
trap cleanup EXIT

rm -rf "$OUT"; mkdir -p "$OUT"

echo "[rec] 启动 Xvfb $DISP"
Xvfb "$DISP" -screen 0 900x600x24 -nolisten tcp >/tmp/router-xvfb.log 2>&1 &
XPID=$!
sleep 1.5

echo "[rec] 启动应用"
DISPLAY="$DISP" "$BIN" >/tmp/router-app.log 2>&1 &
APID=$!

# 等窗口出现
for i in $(seq 1 40); do
  WID=$(DISPLAY="$DISP" xdotool search --name "GoX-Router-Demo" 2>/dev/null | head -1)
  [ -n "$WID" ] && break
  sleep 0.25
done
if [ -z "${WID:-}" ]; then
  echo "[rec] 窗口未出现。app log:"; cat /tmp/router-app.log; exit 1
fi
echo "[rec] 窗口 id=$WID"

# 激活窗口，读几何
DISPLAY="$DISP" xdotool windowactivate "$WID" 2>/dev/null
sleep 0.3
GEO=$(DISPLAY="$DISP" xdotool getwindowgeometry --shell "$WID")
eval "$GEO"  # X, Y, WIDTH, HEIGHT
echo "[rec] 几何 X=$X Y=$Y W=$WIDTH H=$HEIGHT"

# 连拍：以 TRIGGER（opacity 开始插值）为同步点，随后每 110ms 一帧，覆盖 2.4s 淡入。
echo "[rec] 等待首个 TRIGGER（转场起点）..."
: > /tmp/router-app.log
for i in $(seq 1 80); do
  grep -aq "TRIGGER" /tmp/router-app.log 2>/dev/null && break
  sleep 0.05
done
if ! grep -aq "TRIGGER" /tmp/router-app.log 2>/dev/null; then
  echo "[rec] 未等到 TRIGGER。app log:"; cat -v /tmp/router-app.log; exit 1
fi
echo "[rec] TRIGGER 已出现，开始连拍"
grep -aE "NAV|TRIGGER" /tmp/router-app.log | tail -4

# 连拍 50 帧，每 110ms（覆盖 ~5.5s，匹配 6s 转场）
for i in $(seq -w 0 49); do
  DISPLAY="$DISP" import -window root "$OUT/frame-$i.png" 2>/dev/null
  sleep 0.11
done

echo "[rec] 连拍完成: $(ls "$OUT" | wc -l) 帧"
echo "[rec] app log:"; tail -8 /tmp/router-app.log
