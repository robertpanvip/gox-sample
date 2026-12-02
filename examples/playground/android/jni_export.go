//go:build android

package main

// JNI 正向入口（Kotlin → Go）：导出 Java_com_gox_gxhost_GxNative_* 符号，
// 由 Kotlin 的 GxNative.kt external 声明调用。事件参数直接传 ANativeWindow
// 来源（Surface jobject）/坐标/尺寸，不再用 x/mobile 的事件 channel。
//
// 反向 upcall（Go → Kotlin）在 jni_upcall.c：帧唤醒、剪贴板、IME 文本。
// 两个方向都不触碰 gx_android_* 七个 C ABI 符号——那些只在能力层内部使用。

/*
#cgo LDFLAGS: -landroid -llog -ldl -lm
#include <jni.h>
#include <stdlib.h>

// jni_upcall.c 提供（Go → Kotlin）。
extern void  gx_jni_request_frame(void);
extern void  gx_jni_copy_clipboard(const char* text);
extern void  gx_jni_text_input(int kind, const char* text, int arg1, int arg2);
extern void* gx_jni_window_from_surface(JNIEnv* env, jobject surface);
extern void  gx_jni_window_release(void* window);

// jstring ↔ Go string 辅助（JNIEnv 实例方法）。
static const char* gx_jni_get_string_utf_chars(JNIEnv* env, jstring s) {
    return (*env)->GetStringUTFChars(env, s, NULL);
}
static void gx_jni_release_string_utf_chars(JNIEnv* env, jstring s, const char* p) {
    (*env)->ReleaseStringUTFChars(env, s, p);
}
static jstring gx_jni_new_string_utf(JNIEnv* env, const char* s) {
    return (*env)->NewStringUTF(env, s);
}
*/
import "C"

import (
	"fmt"
	"log"
	"unsafe"

	rbandroid "github.com/gox-projects/gox-backend/rust/android"
	"github.com/robertpanvip/gox-playground/ui"
)

// 反向 upcall 的 Go 包装（注入到能力层/装配层）。
func requestFrameUpcall() { C.gx_jni_request_frame() }

func clipboardUpcall(text string) {
	ctext := C.CString(text)
	C.gx_jni_copy_clipboard(ctext)
	C.free(unsafe.Pointer(ctext))
}

// 缓存当前 ANativeWindow*（surfaceCreated 取得，surfaceDestroyed 释放）。
var curWindow unsafe.Pointer

//export Java_com_gox_gxhost_GxNative_nativeInit
func Java_com_gox_gxhost_GxNative_nativeInit(env *C.JNIEnv, clazz C.jclass) {
	defer recoverJNI("nativeInit")
	diagInit() // 恢复文件日志：黑屏时 UI 画不出，用户从 /sdcard/Download/gx-diag.log 抓
	log.Printf("nativeInit: 进入（Kotlin 薄宿主 JNI 装配）")
	if err := initGX(); err != nil {
		log.Printf("!!! initGX 失败: %v", err)
	}
	log.Printf("nativeInit: 完成 setUp=%v gxWin=%v", setUp, gxWin != nil)
}

//export Java_com_gox_gxhost_GxNative_nativeReady
func Java_com_gox_gxhost_GxNative_nativeReady(env *C.JNIEnv, clazz C.jclass) C.jboolean {
	if setUp && gxWin != nil {
		return C.JNI_TRUE
	}
	return C.JNI_FALSE
}

// surfaceCreated：Kotlin 传 Surface 对象，这里取 ANativeWindow* 并建 V2 渲染器。
//export Java_com_gox_gxhost_GxNative_nativeSurfaceCreated
func Java_com_gox_gxhost_GxNative_nativeSurfaceCreated(env *C.JNIEnv, clazz C.jclass, surface C.jobject, w, h C.jint, dpr C.jfloat) {
	defer recoverJNI("nativeSurfaceCreated")
	if err := initGX(); err != nil {
		log.Printf("!!! initGX 失败(surfaceCreated): %v", err)
	}
	curWindow = C.gx_jni_window_from_surface(env, surface)
	if curWindow == nil {
		log.Printf("nativeSurfaceCreated: ANativeWindow_fromSurface 返回 NULL (surface=%p w=%d h=%d)", unsafe.Pointer(surface), int(w), int(h))
		return
	}
	lastW, lastH, lastDpr = int(w), int(h), float32(dpr)
	log.Printf("nativeSurfaceCreated: window=%p 物理=%dx%d dpr=%.2f gxWin=%v", curWindow, int(w), int(h), float32(dpr), gxWin != nil)
	if gxWin != nil {
		gxWin.OnSize(lastW, lastH, lastDpr)
		if err := gxWin.OnSurfaceReady(curWindow); err != nil {
			log.Printf("OnSurfaceReady: %v", err)
		}
	}
	requestFrameUpcall() // 首个 vsync 画第一帧
	log.Printf("nativeSurfaceCreated: 已请求首帧 upcall")
}

// surfaceChanged：尺寸/DPR 更新（SurfaceView 大小变化或旋转）。
//export Java_com_gox_gxhost_GxNative_nativeSurfaceChanged
func Java_com_gox_gxhost_GxNative_nativeSurfaceChanged(env *C.JNIEnv, clazz C.jclass, surface C.jobject, w, h C.jint, dpr C.jfloat) {
	defer recoverJNI("nativeSurfaceChanged")
	lastW, lastH, lastDpr = int(w), int(h), float32(dpr)
	if gxWin == nil {
		return
	}
	// 若 Surface 对象已换（某些设备 surfaceChanged 才给新 holder），重取窗口。
	nw := C.gx_jni_window_from_surface(env, surface)
	if nw != nil && nw != curWindow {
		C.gx_jni_window_release(curWindow)
		curWindow = nw
		_ = gxWin.OnSurfaceReady(curWindow)
	}
	gxWin.OnSize(lastW, lastH, lastDpr)
	lw, lh := gxWin.LogicalSize()
	ui.SetViewport(lw, lh)
	if gxApp != nil {
		_ = gxApp.Render(func() any { return ui.Playground() })
	}
	requestFrameUpcall()
}

// surfaceDestroyed：必须先销毁 V2（释放 GPU/旧 surface），返回后 Kotlin 才释放 Surface。
//export Java_com_gox_gxhost_GxNative_nativeSurfaceDestroyed
func Java_com_gox_gxhost_GxNative_nativeSurfaceDestroyed(env *C.JNIEnv, clazz C.jclass) {
	defer recoverJNI("nativeSurfaceDestroyed")
	if gxWin != nil {
		gxWin.OnSurfaceLost()
	}
	C.gx_jni_window_release(curWindow)
	curWindow = nil
}

// 帧回调：Kotlin Choreographer 每个 vsync 调用 → 能力层 OnPaint（dirty 门控）。
var paintTickCount int

//export Java_com_gox_gxhost_GxNative_nativePaintTick
func Java_com_gox_gxhost_GxNative_nativePaintTick(env *C.JNIEnv, clazz C.jclass, nowNanos C.jlong) {
	defer recoverJNI("nativePaintTick")
	if gxWin == nil {
		if paintTickCount < 5 {
			log.Printf("nativePaintTick#%d: gxWin 为 nil，跳过", paintTickCount)
		}
		return
	}
	// Host 装配注入的 UIExecutor 把 drawNow/RAF 投递到 Host Loop；Kotlin 不跑
	// Host.Run，故每个 paint 周期手动 drain 一轮，等价桌面 DrainTurn。
	if host != nil {
		host.Host().Loop().DrainTurn()
	}
	painted := gxWin.OnPaint()
	if paintTickCount < 8 {
		log.Printf("nativePaintTick#%d: OnPaint painted=%v path=%s", paintTickCount, painted, gxWin.RenderPath())
	}
	paintTickCount++
}

// 触摸：action 对齐 Android MotionEvent（0 down/1 move/2 up/3 cancel）。
//export Java_com_gox_gxhost_GxNative_nativeTouch
func Java_com_gox_gxhost_GxNative_nativeTouch(env *C.JNIEnv, clazz C.jclass, action C.jint, x, y C.jfloat, pid C.jint) {
	defer recoverJNI("nativeTouch")
	if gxWin == nil {
		return
	}
	gxWin.OnTouch(rbandroid.TouchEvent{
		Action:    rbandroid.TouchAction(action),
		X:         float32(x),
		Y:         float32(y),
		PointerID: int(pid),
	})
	// 触摸立即请求帧（按下到首帧无额外延迟）。
	requestFrameUpcall()
}

// IME 文本：Kotlin InputConnection 转发的 commitText/delete/key。
//export Java_com_gox_gxhost_GxNative_nativeTextInput
func Java_com_gox_gxhost_GxNative_nativeTextInput(env *C.JNIEnv, clazz C.jclass, kind C.jint, text C.jstring, arg1, arg2 C.jint) {
	defer recoverJNI("nativeTextInput")
	if gxWin == nil {
		return
	}
	var s string
	if unsafe.Pointer(text) != nil {
		p := C.gx_jni_get_string_utf_chars(env, text)
		if p != nil {
			s = C.GoString(p)
			C.gx_jni_release_string_utf_chars(env, text, p)
		}
	}
	gxWin.OnTextInput(rbandroid.TextInputEvent{
		Kind: rbandroid.TextInputKind(kind),
		Text: s,
		Arg1: int(arg1),
		Arg2: int(arg2),
	})
	requestFrameUpcall()
}

// 诊断串（诊断弹窗/自动化用）。
//export Java_com_gox_gxhost_GxNative_nativeDiag
func Java_com_gox_gxhost_GxNative_nativeDiag(env *C.JNIEnv, clazz C.jclass) C.jstring {
	defer recoverJNI("nativeDiag")
	text := "未初始化"
	if gxWin != nil {
		text = gxWin.FullDiag()
	}
	cstr := C.CString(text)
	defer C.free(unsafe.Pointer(cstr))
	return C.gx_jni_new_string_utf(env, cstr)
}

// 编辑器选区文本（系统 IME 长按复制经 getSelectedText 同步查询）。
// 走 ui.EditorSelectedText() 与桌面/Web/自绘键盘同源，不碰平台协议。
//export Java_com_gox_gxhost_GxNative_nativeSelectedText
func Java_com_gox_gxhost_GxNative_nativeSelectedText(env *C.JNIEnv, clazz C.jclass) C.jstring {
	defer recoverJNI("nativeSelectedText")
	text := ui.EditorSelectedText()
	cstr := C.CString(text)
	defer C.free(unsafe.Pointer(cstr))
	return C.gx_jni_new_string_utf(env, cstr)
}

// 虚拟键盘开关（默认走系统 IME；需要时打开 GX 自绘键盘）。
//export Java_com_gox_gxhost_GxNative_nativeSetImeEnabled
func Java_com_gox_gxhost_GxNative_nativeSetImeEnabled(env *C.JNIEnv, clazz C.jclass, enabled C.jboolean) {
	defer recoverJNI("nativeSetImeEnabled")
	ui.SetKeyboardEnabled(enabled != C.JNI_FALSE)
	if gxApp != nil {
		_ = gxApp.Render(func() any { return ui.Playground() })
	}
	requestFrameUpcall()
}

// E2E 入口：Kotlin 通过 am broadcast 触发（见 GxReceiver.kt），这里打印状态行。
//export Java_com_gox_gxhost_GxNative_nativeE2ECommand
func Java_com_gox_gxhost_GxNative_nativeE2ECommand(env *C.JNIEnv, clazz C.jclass, cmd C.jstring) {
	defer recoverJNI("nativeE2ECommand")
	var command string
	if unsafe.Pointer(cmd) != nil {
		p := C.gx_jni_get_string_utf_chars(env, cmd)
		if p != nil {
			command = C.GoString(p)
			C.gx_jni_release_string_utf_chars(env, cmd, p)
		}
	}
	log.Printf("GXTEST cmd %s", command)
	if gxWin != nil && gxApp != nil {
		log.Printf("GXTEST state %s", ui.TestSnapshot())
		log.Printf("GXTEST elems %s", gxWin.TestElements())
	}
}

// guard：JNI 边界不允许 panic 穿越（会崩 JVM）。
func recoverJNI(where string) {
	if r := recover(); r != nil {
		log.Printf("!!! JNI panic in %s: %v", where, r)
	}
}

var _ = fmt.Sprintf
