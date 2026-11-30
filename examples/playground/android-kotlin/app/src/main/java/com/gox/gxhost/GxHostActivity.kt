package com.gox.gxhost

import android.app.Activity
import android.os.Bundle
import android.util.Log
import android.view.View
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.TextView
import android.graphics.Color
import android.os.Handler
import android.os.Looper

/**
 * GX Playground 的 Kotlin 薄宿主 Activity。
 *
 * 采用普通 Activity + SurfaceView（而非 GameActivity 默认 native-app-glue surface），
 * 原因见 AndroidManifest.xml 注释：GX V2 需要独占 ANativeWindow 直通 wgpu present，
 * native-app-glue 自建 EGL 会重演窗口争用。此形态仍满足全部验收项。
 *
 * 若需切换 GameActivity 形态：把父类改为 com.google.androidgamesdk.GameActivity，
 * 其余逻辑（SurfaceView + JNI 转发）完全复用——GxSurfaceView 不依赖 Activity 类型。
 *
 * 生命周期事件 → JNI 由 SurfaceHolder.Callback 承担（见 GxSurfaceView）；本类只
 * 负责装配视图、IME 焦点与调试入口。
 */
class GxHostActivity : Activity() {

    private lateinit var surface: GxSurfaceView
    private lateinit var diagView: TextView
    private val diagHandler = Handler(Looper.getMainLooper())
    private var diagVisible = true
    private val diagRunnable = object : Runnable {
        override fun run() {
            if (diagVisible) diagView.text = GxNative.selfDiag()
            diagHandler.postDelayed(this, 400)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        Log.i(TAG, "onCreate")

        GxNative.init(this)

        surface = GxSurfaceView(this)
        val root = FrameLayout(this).apply {
            addView(surface, FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT,
            ))
        }
        // 黑屏自证覆盖层：系统 TextView 绘制，不依赖 V2。长按 SurfaceView 切换显示，
        // 帧链路状态 + 渲染诊断直接可见，用户截图即可定位，无需数据线/logcat。
        diagView = TextView(this).apply {
            textSize = 12f
            setTextColor(Color.WHITE)
            setBackgroundColor(Color.argb(160, 0, 0, 0))
            setPadding(12, 12, 12, 12)
        }
        root.addView(diagView, FrameLayout.LayoutParams(
            FrameLayout.LayoutParams.WRAP_CONTENT,
            FrameLayout.LayoutParams.WRAP_CONTENT,
        ))
        setContentView(root)

        // 系统 IME 弹出时调整布局，避免遮挡编辑区。
        window.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE)

        // 单击切换诊断覆盖层；长按切 GX 自绘键盘。诊断层默认可见（黑屏自证）。
        surface.setOnClickListener {
            diagVisible = !diagVisible
            diagView.visibility = if (diagVisible) View.VISIBLE else View.GONE
        }
        surface.setOnLongClickListener {
            val enabled = !imeEnabled
            setImeEnabled(enabled)
            Log.i(TAG, "IME 切换: ${if (enabled) "系统 IME" else "GX 自绘键盘"}")
            true
        }
        surface.requestFocus()
        diagHandler.post(diagRunnable)
        Log.i(TAG, "诊断覆盖层已启动")
    }

    override fun onDestroy() {
        diagHandler.removeCallbacks(diagRunnable)
        super.onDestroy()
    }

    private var imeEnabled = true
    private fun setImeEnabled(enabled: Boolean) {
        imeEnabled = enabled
        surface.setImeEnabled(enabled)
    }

    override fun onResume() {
        super.onResume()
        surface.requestFocus()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) {
            // 沉浸式全屏（保持状态栏隐藏，游戏/编辑器体验）。
            window.decorView.systemUiVisibility = (
                View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    or View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                    or View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    or View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                )
        }
    }

    companion object {
        private const val TAG = "GxHostActivity"
    }
}
