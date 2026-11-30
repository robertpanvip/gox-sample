#!/usr/bin/env bash
# GX Playground Kotlin 薄宿主 —— 纯命令行一键构建（无 Android Studio）。
#
# 产物链路：
#   Rust 静态库 (libgxbackend_rust.a)
#     → Go c-shared (libgoandroid.so，内嵌 Go 能力层 + Rust 内核)
#     → jniLibs/arm64-v8a/  (libgoandroid.so + libc++_shared.so)
#     → gradle assembleDebug → app/build/outputs/apk/debug/app-debug.apk
#
# 用法：
#   ./build.sh                       # 全量构建
#   ./build.sh --skip-rust           # 跳过 Rust 编译（已编译过）
#   ./build.sh --skip-go             # 跳过 Go c-shared（so 已就绪）
#   ./build.sh --apk-only            # 只跑 gradle（so 已就位）
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
PLAYGROUND=$(cd "$HERE/.." && pwd)                          # examples/playground
BACKEND=$(cd "$PLAYGROUND/../../../gox-backend" && pwd)     # workspace/gox-backend
RUST_DIR="$BACKEND/rust/rust"
SO_OUT="$HERE/app/src/main/jniLibs/arm64-v8a"

NDK=${ANDROID_NDK_HOME:-/tmp/android-ndk-r27c}
TC="$NDK/toolchains/llvm/prebuilt/linux-x86_64/sysroot"
CLANG="$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang"
SDK=${ANDROID_HOME:-/tmp/android-sdk}
LIBCXX="$NDK/toolchains/llvm/prebuilt/linux-x86_64/sysroot/usr/lib/aarch64-linux-android/libc++_shared.so"
YOGA=/usr/local/go-packages/pkg/mod/github.com/ahati/yoga-go-binding@v0.1.0/lib/libyogacore.a
YOGA_ANDROID=${YOGA_ANDROID:-/tmp/yoga-android-binding/lib/libyogacore.a}

SKIP_RUST=0; SKIP_GO=0
for a in "$@"; do
  case "$a" in
    --skip-rust) SKIP_RUST=1 ;;
    --skip-go|--apk-only) SKIP_GO=1; SKIP_RUST=1 ;;
    *) echo "未知参数: $a" >&2; exit 2 ;;
  esac
done

echo "== [1/4] Rust aarch64 静态库 =="
if [ "$SKIP_RUST" -eq 0 ]; then
  cd "$RUST_DIR"
  export CC_aarch64_linux_android="$CLANG"
  export AR_aarch64_linux_android="$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin/llvm-ar"
  export CARGO_TARGET_AARCH64_LINUX_ANDROID_LINKER="$CLANG"
  cargo build --release --target aarch64-linux-android
  echo "   静态库: $RUST_DIR/target/aarch64-linux-android/release/libgxbackend_rust.a"
else
  echo "   跳过"
fi

echo "== [2/4] Go c-shared (libgoandroid.so) =="
if [ "$SKIP_GO" -eq 0 ]; then
  cp "$YOGA" /tmp/yogacore.host.bak
  cp "$YOGA_ANDROID" "$YOGA"
  restore_yoga() { cp /tmp/yogacore.host.bak "$YOGA"; }
  trap restore_yoga EXIT
  cd "$PLAYGROUND"
  export CC="$CLANG" CGO_ENABLED=1 GOOS=android GOARCH=arm64
  export CGO_CFLAGS="-I$TC/usr/include"
  export CGO_LDFLAGS="-L$RUST_DIR/target/aarch64-linux-android/release"
  export GOTOOLCHAIN=go1.27.4
  go build -buildmode=c-shared -o /tmp/libgoandroid.so ./android
  echo "   so: /tmp/libgoandroid.so ($(du -h /tmp/libgoandroid.so | cut -f1))"
else
  echo "   跳过（使用 /tmp/libgoandroid.so）"
fi

echo "== [3/4] 组装 jniLibs =="
mkdir -p "$SO_OUT"
cp /tmp/libgoandroid.so "$SO_OUT/libgoandroid.so"
cp "$LIBCXX" "$SO_OUT/libc++_shared.so"
echo "   $SO_OUT: $(ls "$SO_OUT" | tr '\n' ' ')"

echo "== [4/4] Gradle assembleDebug =="
cd "$HERE"
export ANDROID_HOME="$SDK" ANDROID_SDK_ROOT="$SDK"
./gradlew assembleDebug --no-daemon

APK="$HERE/app/build/outputs/apk/debug/app-debug.apk"
OUT="/workspace/GX-KotlinHost.apk"
cp "$APK" "$OUT"
echo "== 完成: $OUT =="
echo "   安装: adb install -r $OUT"
echo "   E2E : python3 $PLAYGROUND/../../scripts/e2e/playground_android_kotlin.py --serial <serial> --apk $OUT"
