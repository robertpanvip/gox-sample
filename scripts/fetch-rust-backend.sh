#!/usr/bin/env bash
# 从 gox-backend 的 GitHub Release（rust-prebuilt）下载预编译的 Rust 后端静态库，
# 落到 cgo 期望的 rust/rust/target/release/libgxbackend_rust.a。
#
# 背景：libgxbackend_rust 由 wgpu/glyphon/cosmic-text 等重型依赖编译而成，
# Windows 上 windows-gnu 全量编译成本极高。三平台库由 CI 统一预编译发布到
# rust-prebuilt release（见 gox-backend/.github/workflows/release.yml），
# 本地/CI 构建桌面 exe 时只需下载落位，不再各自 cargo build。
#
# 重要：本脚本下载的是 release 上的库。若你本地改了 Rust 源码，需先走
# release workflow 重新发布，再运行本脚本，exe 才会带上改动。
#
# 用法：
#   ./scripts/fetch-rust-backend.sh            # 按当前平台下载，已存在则跳过
#   FORCE=1 ./scripts/fetch-rust-backend.sh    # 强制重新下载
#   TAG=rust-v0.2 ./scripts/fetch-rust-backend.sh  # 指定 release tag
set -euo pipefail

REPO="$(cd "$(dirname "$0")/.." && pwd)"
TARGET_LIB="$REPO/../gox-backend/rust/rust/target/release/libgxbackend_rust.a"
RELEASE_TAG="${TAG:-rust-prebuilt}"
ASSET_BASE="https://github.com/gox-projects/gox-backend/releases/download/${RELEASE_TAG}"

# 平台 → release asset 名（与 CI matrix 的 platform 列一致）。
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*|Windows_NT) PLATFORM="windows-x86_64" ;;
  Darwin)                          PLATFORM="macos-aarch64" ;;
  Linux)                           PLATFORM="linux-x86_64" ;;
  *) echo "不支持的平台: $(uname -s)，请手动下载并设置 TARGET_LIB" >&2; exit 1 ;;
esac

if [ -s "$TARGET_LIB" ] && [ "${FORCE:-0}" != "1" ]; then
  echo "[fetch-rust-backend] 库已存在: $TARGET_LIB（FORCE=1 可强制重下）"
  exit 0
fi

ASSET="gxbackend-rust-${PLATFORM}.tar.gz"
URL="${ASSET_BASE}/${ASSET}"
echo "[fetch-rust-backend] 平台=$PLATFORM 下载 $URL"

mkdir -p "$(dirname "$TARGET_LIB")"
TMPDIR_DL="$(mktemp -d)"
trap 'rm -rf "$TMPDIR_DL"' EXIT

curl -fsSL --retry 3 "$URL" -o "$TMPDIR_DL/$ASSET" \
  || { echo "下载失败: $URL（检查网络或 release tag=$RELEASE_TAG）" >&2; exit 1; }

# tar 内是裸文件名 libgxbackend_rust.a，直接解到目标目录。
tar xzf "$TMPDIR_DL/$ASSET" -C "$(dirname "$TARGET_LIB")" \
  || { echo "解包失败: $ASSET" >&2; exit 1; }

[ -s "$TARGET_LIB" ] || { echo "落位后库为空: $TARGET_LIB" >&2; exit 1; }
echo "[fetch-rust-backend] OK: $TARGET_LIB ($(du -h "$TARGET_LIB" | cut -f1))"
