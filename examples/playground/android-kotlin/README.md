# GX Playground — Kotlin 薄宿主（Android）

用 **Kotlin 薄宿主 + JNI 双向桥** 替换 `golang.org/x/mobile`（NativeActivity）的 Android 接入层。Go 能力层与 Rust 内核的业务逻辑不变，`gx_android_*` 七个 C ABI 符号与 Rust 内核代码零改动。

## 架构

```
Kotlin 宿主（GxHostActivity + GxSurfaceView）
   │  正向 JNI：Java_com_gox_gxhost_GxNative_*（Kotlin → Go）
   │  反向 upcall：AttachCurrentThread → GxNative.requestFrame/copyToClipboard（Go → Kotlin）
   ▼
Go 能力层 gox-backend/android（gxapp.Backend + Window 状态机 / PaintClock / 触摸语义）
   │  gx_android_* C ABI（七个符号，不变）
   ▼
Rust 内核 gox-backend/rust（wgpu + glyphon，直通 ANativeWindow）
```

**关键收益（迁移动机全部解决）**：

| x/mobile 天花板 | Kotlin 宿主方案 |
|---|---|
| paint 不经 Choreographer，伪 vsync，90/120Hz 对不齐 | `PaintClock.RequestFrame` → JNI upcall → `Choreographer.postFrameCallback`，帧严格对齐 vsync |
| IME 无支持，自造 gx-vk-key | `SurfaceView.onCreateInputConnection` → 系统 IME → `TextInputSink`；虚拟键盘保留但默认关闭 |
| NativeActivity 过渡方案 | 普通 Activity + SurfaceView（亦可切 GameActivity），宿主完全掌控 ANativeWindow |
| E2E 只能 logcat | `am broadcast -a com.gox.gxhost.E2E --es cmd ...` 触发入口 + logcat 桥 |

## 构建（纯命令行，无 Android Studio）

前置：JDK 17+、NDK r27c（`/tmp/android-ndk-r27c`）、Android SDK 34（`/tmp/android-sdk`）、Go 1.27+、Rust（aarch64-linux-android target）、gradle wrapper 自带。

```bash
cd examples/playground/android-kotlin
./build.sh                       # 全量：Rust → Go c-shared → jniLibs → gradle → 签名 APK
./build.sh --skip-rust           # Rust 已编译过
./build.sh --skip-go             # so 已就绪，只走 gradle
./build.sh --apk-only            # 只打包（so 已放入 jniLibs）
```

产物：`/workspace/GX-KotlinHost.apk`（arm64-v8a，Gradle debug 签名）。

安装：`adb install -r /workspace/GX-KotlinHost.apk`

> **Gradle 下载**：`gradle-wrapper.properties` 默认指向腾讯云镜像（国内可达）；若在海外或镜像失效，改回 `https://services.gradle.org/distributions/gradle-8.9-bin.zip`。AGP 8.7.3 需 Gradle 8.9+，请保持该版本。

### 分步（等价 build.sh，便于调试）

```bash
# 1. Rust 静态库
cd ../../../gox-backend/rust/rust
export CC_aarch64_linux_android=/tmp/android-ndk-r27c/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang
cargo build --release --target aarch64-linux-android

# 2. Go c-shared（注意临时把 yoga libyogacore.a 换成 android 版，构建后恢复）
cd ../../gox/examples/playground   # 实际路径见 build.sh
export CC=$CLANG CGO_ENABLED=1 GOOS=android GOARCH=arm64 GOTOOLCHAIN=go1.27.4
go build -buildmode=c-shared -o /tmp/libgoandroid.so ./android

# 3. jniLibs（libgoandroid.so + libc++_shared.so）
cp /tmp/libgoandroid.so app/src/main/jniLibs/arm64-v8a/
cp $NDK/.../libc++_shared.so app/src/main/jniLibs/arm64-v8a/

# 4. gradle
./gradlew assembleDebug --no-daemon
```

## 事件流对照表（迁移前 → 迁移后 → Go 方法）

| 类别 | x/mobile 事件 | Kotlin 宿主事件 | Go 入口（能力层方法） |
|---|---|---|---|
| 生命周期-可见 | `lifecycle.Event` CrossOn | `surfaceCreated` | `nativeSurfaceCreated` → `Window.OnSurfaceReady(ANativeWindow*)` |
| 生命周期-隐藏 | `lifecycle.Event` CrossOff | `surfaceDestroyed` | `nativeSurfaceDestroyed` → `Window.OnSurfaceLost()` |
| 尺寸 | `size.Event`（WidthPx/HeightPx/PixelsPerPt） | `surfaceChanged(w,h)` + DPR=`displayMetrics.density` | `nativeSurfaceChanged` → `Window.OnSize(physW,physH,dpr)` |
| 帧 | `paint.Event`（a.Send 自由奔跑） | `Choreographer.postFrameCallback` 回调 | `nativePaintTick` → `Window.OnPaint()` |
| 帧唤醒 | `a.Send(paint.Event{})` | JNI upcall → `GxNative.requestFrame()` | `PaintClock.send`（注入 requestFrameUpcall） |
| 触摸 | `touch.Event` | `MotionEvent`（action/x/y/pointerId） | `nativeTouch` → `Window.OnTouch(TouchEvent)` |
| IME 文本 | 无（gx-vk-key 虚拟键盘） | `InputConnection.commitText/delete/key` | `nativeTextInput` → `Window.OnTextInput(TextInputEvent)` |
| 剪贴板 | `RunOnJVM` + JNI 反射 | JNI upcall → `GxNative.copyToClipboard` | `SetClipboard` 注入 clipboardUpcall |
| ANativeWindow 获取 | JNI 反射 NativeActivity 私有字段 | `ANativeWindow_fromSurface(Surface)` | `jni_upcall.c` 直传指针，无反射 |

## Go 侧改动清单

| 文件 | 改动 |
|---|---|
| `gox-backend/rust/android/renderer.go` | 删 `RunOnJVM`/JNI 反射取窗口；ANativeWindow 由 JNI 直传；剪贴板改注入式 |
| `gox-backend/rust/android/window.go` | `OnSurfaceReady` 去 `gl.Context` 收 `unsafe.Pointer`；删 GLES blit 回退；`OnTouch` 用 `TouchEvent`；加 `TextInputSink` |
| `gox-backend/rust/android/blit_es.go` | **删除**（GLES 回退路径） |
| `gox-backend/rust/android/clock.go` | 注释更新：send 改为 JNI upcall（代码逻辑不变） |
| `gox-backend/rust/android/go.mod` | 移除 `golang.org/x/mobile` 及 `x/exp/shiny` |
| `gox/examples/playground/android/main.go` | 去掉 `app.Main` 循环，装配改由 `initGX()` 驱动 |
| `gox/examples/playground/android/jni_export.go` | **新增**：11 个 JNI 导出函数 + 反向 upcall 注入 |
| `gox/examples/playground/android/jni_upcall.c` | **新增**：JavaVM 缓存、帧/剪贴板/IME upcall、ANativeWindow_fromSurface |
| `gox/examples/playground/android/textinput.go` | **新增**：TextInputSink → 编辑器业务映射 |
| `gox/examples/playground/go.mod` | 移除 `golang.org/x/mobile` |

**未改动（冻结契约）**：`gx_android_*` 七个 C ABI 符号、`rust/rust/src/android_abi.rs`、Rust 内核（wgpu/glyphon）、`gxapp.Backend/Window` 公开 API、桌面端与 Web 端全部代码。

## E2E

```bash
# 桥脚本（logcat GXTEST state/elems/dpr + adb 注入触摸）
python3 /workspace/gox/scripts/e2e/playground_android.py --serial <serial> --apk /workspace/GX-KotlinHost.apk

# 手动触发状态快照
adb shell am broadcast -a com.gox.gxhost.E2E --es cmd state
adb logcat -s GoLog:I
```

## 验收清单（真机/模拟器）

1. 打开 app 显示 GX Playground，V2 路径为 `v2-wgpu`（诊断角标/按钮）
2. 连续动画（光标 blink）期间帧间隔 ≈ 刷新周期（`adb shell dumpsys SurfaceFlinger --latency`）
3. 无变化时零绘制（logcat 无刷帧日志）
4. 触摸按下到首帧响应无额外一帧延迟
5. 编辑/运行/终端/主题切换/示例切换功能正常
6. 系统 IME 弹出，commitText 输入到编辑器；长按切换 GX 自绘键盘

## 已知取舍

- **yoga 仍保留**：V2 主渲染用 Rust 内核布局，但触摸命中框（hits）由 Skia 后端 `layout.go`（yoga）计算。彻底移除 yoga 需让 Rust 在 apply 时导出命中框——属于改 C ABI/Rust 内核，与本次冻结契约冲突，列为后续优化项。
- **包名变更**：从 `org.golang.todo.android`（x/mobile）改为 `com.gox.gxhost`。与旧 APK 不覆盖，是新应用。如需同包名覆盖，改 `app/build.gradle.kts` 的 `applicationId` 与 Manifest 的 `namespace` 即可（注意 JNI 类名需同步）。
