package com.gox.gxhost

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.util.Log
import android.view.Choreographer
import android.view.Surface
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger

/**
 * Kotlin 薄宿主 ↔ Go 能力层的 JNI 双向桥。
 *
 * 正向（Kotlin → Go）：native* external 函数，符号由 Go c-shared 的
 *   //export Java_com_gox_gxhost_GxNative_* 导出（libgoandroid.so）。
 * 反向（Go → Kotlin）：本 object 的 @JvmStatic 方法由 Go 侧 jni_upcall.c
 *   经 AttachCurrentThread + CallStaticVoidMethod 调用。
 *
 * 帧循环核心：Go 的 PaintClock.RequestFrame → JNI upcall → [requestFrame]
 *   → Choreographer.postFrameCallback → 下一 vsync 回调调 Go nativePaintTick。
 * 这取代了 x/mobile 的 a.Send(paint.Event{}) 自由奔跑（伪 vsync），使帧节奏
 * 严格对齐显示器刷新周期；无变化时 Go dirty 门控短路，回调空跑不绘制。
 */
object GxNative : Choreographer.FrameCallback {

    private const val TAG = "GxNative"
    private const val LIB = "goandroid"

    @Volatile
    private var initialized = false

    private val framePosted = AtomicBoolean(false)
    private var choreographer: Choreographer? = null
    private var appContext: Context? = null

    // 黑屏自证计数：SurfaceView 若完全不绘制，屏幕覆盖层仍可读到这些值。
    val frameRequested = AtomicInteger(0)
    val frameDelivered = AtomicInteger(0)
    @Volatile var surfaceState: String = "none"
    @Volatile var lastDiag: String = ""

    /** 文本输入回调：由 Go IME sink 消费（对齐 TouchSink 模式）。 */
    @Volatile
    var textInputHandler: ((kind: Int, text: String, arg1: Int, arg2: Int) -> Unit)? = null

    init {
        System.loadLibrary(LIB)
    }

    /** 由 Activity.onCreate 调用：初始化 JNI 桥与 Choreographer。 */
    fun init(context: Context) {
        appContext = context.applicationContext
        choreographer = Choreographer.getInstance()
        if (!initialized) {
            nativeInit()
            initialized = true
        }
    }

    fun isReady(): Boolean = initialized && nativeReady()

    // ---- 正向 JNI（Kotlin → Go）----

    @JvmStatic private external fun nativeInit()
    @JvmStatic private external fun nativeReady(): Boolean

    @JvmStatic external fun nativeSurfaceCreated(surface: Surface, w: Int, h: Int, dpr: Float)
    @JvmStatic external fun nativeSurfaceChanged(surface: Surface, w: Int, h: Int, dpr: Float)
    @JvmStatic external fun nativeSurfaceDestroyed()
    @JvmStatic external fun nativePaintTick(nowNanos: Long)
    @JvmStatic external fun nativeTouch(action: Int, x: Float, y: Float, pointerId: Int)
    @JvmStatic external fun nativeTextInput(kind: Int, text: String?, arg1: Int, arg2: Int)
    @JvmStatic external fun nativeDiag(): String
    // 同步查询 Go 编辑器选区文本（系统复制用），返回 jstring。
    @JvmStatic external fun nativeSelectedText(): String
    @JvmStatic external fun nativeSetImeEnabled(enabled: Boolean)
    @JvmStatic external fun nativeE2ECommand(cmd: String)

    // ---- 反向 JNI（Go → Kotlin，@JvmStatic 供 C 侧 CallStaticVoidMethod）----

    /**
     * Go 请求一帧：post 一次 Choreographer 回调（CAS 去重，避免堆积）。
     * 下一 vsync 的 doFrame 里调 Go nativePaintTick，触控/动画都走这条路径。
     */
    @JvmStatic
    fun requestFrame() {
        frameRequested.incrementAndGet()
        if (!framePosted.compareAndSet(false, true)) return
        val ch = choreographer
        if (ch == null) {
            framePosted.set(false)
            return
        }
        ch.postFrameCallback(this)
    }

    override fun doFrame(frameTimeNanos: Long) {
        frameDelivered.incrementAndGet()
        framePosted.set(false)
        try {
            nativePaintTick(frameTimeNanos)
        } catch (t: Throwable) {
            Log.e(TAG, "paintTick 失败: ${t.message}", t)
        }
        // 动画续帧由 Go 侧 dirty 内再次 RequestFrame 触发新的 requestFrame upcall；
        // 这里不主动重 post，确保「无变化零绘制」。
    }

    /** 屏幕覆盖层用的运行时自检串（不依赖 V2 渲染，黑屏也能显示）。 */
    fun selfDiag(): String {
        val d = try { nativeDiag() } catch (t: Throwable) { "diag异常:${t.message}" }
        lastDiag = d
        return "ready=${isReady()} surface=$surfaceState\nreq=${frameRequested.get()} delivery=${frameDelivered.get()}\n$d"
    }

    /** Go 侧诊断弹窗「一键复制」→ 系统剪贴板。 */
    @JvmStatic
    fun copyToClipboard(text: String) {
        val ctx = appContext ?: return
        val cm = ctx.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return
        val clip = ClipData.newPlainText("GX diag", text)
        cm.setPrimaryClip(clip)
        Log.i(TAG, "诊断文本已复制 (${text.length} chars)")
    }

    /** Go 侧 IME sink → Kotlin 文本处理（编辑器由 Go 业务层处理）。 */
    @JvmStatic
    fun onTextInput(kind: Int, text: String?, arg1: Int, arg2: Int) {
        textInputHandler?.invoke(kind, text ?: "", arg1, arg2)
    }

    fun diag(): String = try {
        nativeDiag()
    } catch (t: Throwable) {
        "诊断失败: ${t.message}"
    }
}
