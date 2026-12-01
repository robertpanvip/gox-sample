/*
 * Kotlin 薄宿主 ↔ Go 能力层的 JNI 反向通道（Go → Kotlin upcall）。
 *
 * 迁移后 Go 侧不再用 x/mobile 的 RunOnJVM，也不再用 native_window_jni.c 的
 * 反射链取 ANativeWindow。本文件提供：
 *   1) JNI_OnLoad 缓存 JavaVM（c-shared 被 System.loadLibrary 加载时调用）；
 *   2) gx_jni_request_frame()  → Kotlin GxNative.requestFrame()（Choreographer）；
 *   3) gx_jni_copy_clipboard() → Kotlin GxNative.copyToClipboard(String)；
 *   4) gx_jni_window_from_surface() → ANativeWindow_fromSurface(Surface)。
 *
 * Go 侧由 jni_export.go 的 cgo 声明调用这些函数；事件入口则由 Kotlin 调
 * Java_com_gox_gxhost_GxNative_*（Go //export）正向传入。
 *
 * 所有 upcall 都通过 AttachCurrentThread 拿 JNIEnv，调用完 Detach（若本线程
 * 是新 attach 的），因此可从 Go 的任意 goroutine 安全发起。Kotlin 回调方法
 * 内部只做 postFrameCallback / ClipboardManager / 文本入队等轻量操作，且
 * Choreographer 回调会切回主线程，避免跨线程操作 UI。
 */
#include <jni.h>
#include <android/native_window_jni.h>
#include <string.h>
#include <stdint.h>

static JavaVM *g_gx_vm = NULL;
static jclass g_gx_native_cls = NULL;     /* com.gox.gxhost.GxNative 全局引用 */
static jmethodID g_mid_request = NULL;
static jmethodID g_mid_copy = NULL;
static jmethodID g_mid_text = NULL;

/* Kotlin 侧回调类与方法签名（与 GxNative.kt 保持一致）。 */
#define GX_NATIVE_CLASS "com/gox/gxhost/GxNative"

static JNIEnv *attach_env(int *attached) {
    JNIEnv *env = NULL;
    if (g_gx_vm == NULL) return NULL;
    *attached = 0;
    if ((*g_gx_vm)->GetEnv(g_gx_vm, (void **)&env, JNI_VERSION_1_6) == JNI_OK) {
        return env;
    }
    if ((*g_gx_vm)->AttachCurrentThread(g_gx_vm, &env, NULL) == JNI_OK) {
        *attached = 1;
        return env;
    }
    return NULL;
}

static void detach_env(int attached) {
    if (attached && g_gx_vm != NULL) {
        (*g_gx_vm)->DetachCurrentThread(g_gx_vm);
    }
}

/* 确保 GxNative 类引用与方法 ID 已缓存（首次 upcall 时懒加载）。 */
static JNIEnv *prepare(JNIEnv *env) {
    if (g_gx_native_cls != NULL) return env;
    jclass local = (*env)->FindClass(env, GX_NATIVE_CLASS);
    if (local == NULL) {
        if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
        return NULL;
    }
    g_gx_native_cls = (jclass)(*env)->NewGlobalRef(env, local);
    (*env)->DeleteLocalRef(env, local);
    if (g_gx_native_cls == NULL) return NULL;
    g_mid_request = (*env)->GetStaticMethodID(env, g_gx_native_cls, "requestFrame", "()V");
    g_mid_copy    = (*env)->GetStaticMethodID(env, g_gx_native_cls, "copyToClipboard", "(Ljava/lang/String;)V");
    g_mid_text    = (*env)->GetStaticMethodID(env, g_gx_native_cls, "onTextInput", "(ILjava/lang/String;II)V");
    return env;
}

/* c-shared 加载入口：缓存 JavaVM。Kotlin 的 System.loadLibrary 会调用它。 */
JNIEXPORT jint JNICALL JNI_OnLoad(JavaVM *vm, void *reserved) {
    g_gx_vm = vm;
    return JNI_VERSION_1_6;
}

JNIEXPORT void JNICALL JNI_OnUnload(JavaVM *vm, void *reserved) {
    JNIEnv *env = NULL;
    if ((*vm)->GetEnv(vm, (void **)&env, JNI_VERSION_1_6) == JNI_OK &&
        g_gx_native_cls != NULL) {
        (*env)->DeleteGlobalRef(env, g_gx_native_cls);
    }
    g_gx_native_cls = NULL;
    g_gx_vm = NULL;
}

/* Go → Kotlin：请求下一帧（Kotlin 内 Choreographer.postFrameCallback）。 */
void gx_jni_request_frame(void) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env == NULL) return;
    env = prepare(env);
    if (env != NULL && g_mid_request != NULL) {
        (*env)->CallStaticVoidMethod(env, g_gx_native_cls, g_mid_request);
        if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
    }
    detach_env(attached);
}

/* Go → Kotlin：复制诊断文本到系统剪贴板。 */
void gx_jni_copy_clipboard(const char *text) {
    if (text == NULL) return;
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env == NULL) return;
    env = prepare(env);
    if (env != NULL && g_mid_copy != NULL) {
        jstring s = (*env)->NewStringUTF(env, text);
        if (s != NULL) {
            (*env)->CallStaticVoidMethod(env, g_gx_native_cls, g_mid_copy, s);
            (*env)->DeleteLocalRef(env, s);
            if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
        }
    }
    detach_env(attached);
}

/* Go → Kotlin：转发系统 IME 文本事件（给编辑器）。 */
void gx_jni_text_input(int kind, const char *text, int arg1, int arg2) {
    int attached = 0;
    JNIEnv *env = attach_env(&attached);
    if (env == NULL) return;
    env = prepare(env);
    if (env != NULL && g_mid_text != NULL) {
        jstring s = (text != NULL) ? (*env)->NewStringUTF(env, text) : NULL;
        (*env)->CallStaticVoidMethod(env, g_gx_native_cls, g_mid_text,
                                     (jint)kind, s, (jint)arg1, (jint)arg2);
        if (s != NULL) (*env)->DeleteLocalRef(env, s);
        if ((*env)->ExceptionCheck(env)) (*env)->ExceptionClear(env);
    }
    detach_env(attached);
}

/* ANativeWindow* 提取：Kotlin 传 Surface jobject，这里转 ANativeWindow*。
 * 替代旧 native_window_jni.c 的 android.app.NativeActivity 私有字段反射链。 */
void *gx_jni_window_from_surface(JNIEnv *env, jobject surface) {
    if (env == NULL || surface == NULL) return NULL;
    return (void *)ANativeWindow_fromSurface(env, surface);
}

/* 释放 ANativeWindow 引用（surfaceDestroyed 时配对 FromSurface）。 */
void gx_jni_window_release(void *window) {
    if (window != NULL) {
        ANativeWindow_release((ANativeWindow *)window);
    }
}
