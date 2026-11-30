package com.gox.gxhost

import android.content.Context
import android.graphics.Rect
import android.os.Build
import android.util.AttributeSet
import android.util.Log
import android.view.KeyEvent
import android.view.MotionEvent
import android.view.SurfaceHolder
import android.view.SurfaceView
import android.view.inputmethod.BaseInputConnection
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputConnection
import kotlin.math.roundToInt

/**
 * GX 渲染表面：SurfaceView + SurfaceHolder.Callback。
 *
 * 平台职责（薄宿主）：
 *  - surfaceCreated/Changed/Destroyed → JNI 转发给 Go（含 ANativeWindow 直传）；
 *  - onTouchEvent 全量转发（action/x/y/pointerId）；
 *  - onCreateInputConnection 提供系统 IME 通道（commitText/delete/key → Go）。
 *
 * 「薄」体现在：本类无渲染逻辑、无布局计算、无业务状态——全部在 Rust 内核 +
 * Go 能力层。宿主只做平台事件的搬运工与生命周期属主。
 */
class GxSurfaceView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : SurfaceView(context, attrs), SurfaceHolder.Callback {

    private var dpr = 1f
    private var imeEnabled = true

    init {
        holder.addCallback(this)
        // 半透明/不透明由 Rust present 决定；SurfaceView 默认 OPAQUE 便于 wgpu 直通。
        holder.setFormat(android.graphics.PixelFormat.OPAQUE)
        isFocusable = true
        isFocusableInTouchMode = true
        requestFocus()
    }

    // ---- SurfaceHolder.Callback ----

    override fun surfaceCreated(holder: SurfaceHolder) {
        Log.i(TAG, "surfaceCreated")
        GxNative.surfaceState = "created ${width}x${height}"
        updateDpr()
        GxNative.nativeSurfaceCreated(holder.surface, width.coerceAtLeast(1), height.coerceAtLeast(1), dpr)
    }

    override fun surfaceChanged(holder: SurfaceHolder, format: Int, w: Int, h: Int) {
        Log.i(TAG, "surfaceChanged ${w}x${h}")
        GxNative.surfaceState = "changed ${w}x${h}"
        updateDpr()
        GxNative.nativeSurfaceChanged(holder.surface, w.coerceAtLeast(1), h.coerceAtLeast(1), dpr)
    }

    override fun surfaceDestroyed(holder: SurfaceHolder) {
        Log.i(TAG, "surfaceDestroyed")
        GxNative.surfaceState = "destroyed"
        // 契约：先让 Go 销毁 V2（释放 GPU/旧 surface 占用），返回后 Surface 才失效。
        GxNative.nativeSurfaceDestroyed()
    }

    private fun updateDpr() {
        // 沿用历史换算：x/mobile 的 e.PixelsPerPt * 72 / 160 == densityDpi / 160。
        // Android 的 displayMetrics.density 正是 densityDpi/160（物理px / dp）。
        dpr = resources.displayMetrics.density.takeIf { it > 0f } ?: 1f
    }

    // ---- 触摸：全量转发（含多指 pointerId）----

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!GxNative.isReady()) return false
        val action = when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> 0
            MotionEvent.ACTION_MOVE -> 1
            MotionEvent.ACTION_UP -> 2
            MotionEvent.ACTION_CANCEL -> 3
            MotionEvent.ACTION_POINTER_DOWN -> 0
            MotionEvent.ACTION_POINTER_UP -> 2
            else -> 1
        }
        val pointerIndex = if (event.actionMasked == MotionEvent.ACTION_POINTER_DOWN ||
            event.actionMasked == MotionEvent.ACTION_POINTER_UP
        ) event.actionIndex else 0
        val x = event.getX(pointerIndex)
        val y = event.getY(pointerIndex)
        val pid = event.getPointerId(pointerIndex)
        GxNative.nativeTouch(action, x, y, pid)
        return true
    }

    // ---- 系统 IME 通道 ----

    fun setImeEnabled(enabled: Boolean) {
        imeEnabled = enabled
        GxNative.nativeSetImeEnabled(enabled)
        if (enabled) {
            requestFocus()
        }
    }

    override fun onCreateInputConnection(outAttrs: EditorInfo): InputConnection? {
        if (!imeEnabled) return null
        outAttrs.inputType = EditorInfo.TYPE_CLASS_TEXT or EditorInfo.TYPE_TEXT_FLAG_MULTI_LINE
        outAttrs.imeOptions = EditorInfo.IME_FLAG_NO_ENTER_ACTION
        return object : BaseInputConnection(this, true) {
            // 拼音组合缓冲：仅缓存在本层，组合中间态（"n"/"ni"/"nihao"）绝不进
            // Go 编辑器——与 Web 端 compositionstart 期间跳过、结束一次性提交同语义。
            // BaseInputConnection 默认把 setComposingText 当 commitText 处理，正是
            // 中间态灌进源码的根因，故必须 override 且不调 super。
            private var composing = ""

            override fun setComposingText(text: CharSequence?, newCursorPosition: Int): Boolean {
                composing = text?.toString().orEmpty()
                return true // 吞掉中间态，不转发、不 super。
            }

            override fun commitText(text: CharSequence?, newCursorPosition: Int): Boolean {
                val s = text?.toString().orEmpty()
                composing = "" // commit 隐式结束组合区，清缓冲，避免随后 finish 重复提交。
                if (s.isNotEmpty()) GxNative.nativeTextInput(KIND_COMMIT, s, 0, 0)
                return true // 文本由 Go 编辑器 owns，不调 super 避免双份。
            }

            override fun finishComposingText(): Boolean {
                // 兜底：少数输入法只在 finish 时上屏（不走 commitText），此时提交缓冲。
                if (composing.isNotEmpty()) {
                    GxNative.nativeTextInput(KIND_COMMIT, composing, 0, 0)
                    composing = ""
                }
                return true
            }

            override fun deleteSurroundingText(beforeLength: Int, afterLength: Int): Boolean {
                GxNative.nativeTextInput(KIND_DELETE, "", beforeLength, afterLength)
                // 不调用 super：文本状态由 Go 编辑器 owns，避免双份。
                return true
            }

            // 系统长按菜单「复制」走这里：同步查询 Go 编辑器的选区文本。
            override fun getSelectedText(flags: Int): CharSequence? {
                val s = GxNative.nativeSelectedText()
                return s.ifEmpty { null }
            }

            // 系统长按菜单「全选」→ Go 编辑器命令（Go 侧已有 EditorSelectAll）。
            override fun performContextMenuAction(id: Int): Boolean {
                if (id == android.R.id.selectAll) {
                    GxNative.nativeTextInput(KIND_KEY, "selectall", 0, 0)
                    return true
                }
                return super.performContextMenuAction(id)
            }

            override fun sendKeyEvent(event: KeyEvent): Boolean {
                if (event.action == KeyEvent.ACTION_DOWN) {
                    val name = keyName(event.keyCode)
                    if (name != null) {
                        GxNative.nativeTextInput(KIND_KEY, name, event.keyCode, 0)
                        return true
                    }
                }
                return super.sendKeyEvent(event)
            }
        }
    }

    private fun keyName(code: Int): String? = when (code) {
        KeyEvent.KEYCODE_ENTER, KeyEvent.KEYCODE_NUMPAD_ENTER -> "enter"
        KeyEvent.KEYCODE_DEL -> "backspace"
        KeyEvent.KEYCODE_FORWARD_DEL -> "delete"
        KeyEvent.KEYCODE_DPAD_LEFT -> "left"
        KeyEvent.KEYCODE_DPAD_RIGHT -> "right"
        KeyEvent.KEYCODE_DPAD_UP -> "up"
        KeyEvent.KEYCODE_DPAD_DOWN -> "down"
        KeyEvent.KEYCODE_MOVE_HOME -> "home"
        KeyEvent.KEYCODE_MOVE_END -> "end"
        else -> null
    }

    companion object {
        private const val TAG = "GxSurfaceView"
        const val KIND_COMMIT = 0
        const val KIND_DELETE = 1
        const val KIND_KEY = 2
    }
}
