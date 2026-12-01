package com.gox.gxhost

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.view.Gravity
import android.view.ViewGroup
import android.widget.Button
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import java.io.BufferedReader
import java.io.File
import java.io.InputStreamReader

/**
 * 崩溃诊断屏（LAUNCHER）。
 *
 * 设计要点：**本类绝不加载 libgoandroid.so，也不引用 GxNative**（GxNative 的 object
 * init 会 System.loadLibrary，native 层若启动即崩会把本屏一起带崩）。这里只用 Android
 * 系统 API 读两样东西：
 *   1. logcat 里上次的 FATAL/panic/abort/backtrace —— native 崩溃的堆栈；
 *   2. app 私有目录的阶段标记 + Java 崩溃堆栈（由 GxHostActivity 落盘）。
 *
 * 用户打开 App 先看到本屏，拍照/复制发回即可；点「启动 GX」才进真正的宿主。
 */
class GxDiagActivity : Activity() {

    private lateinit var logView: TextView
    private val ui = Handler(Looper.getMainLooper())

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val copyBtn = Button(this).apply {
            text = "一键复制全部诊断"
            textSize = 15f
        }
        val startBtn = Button(this).apply {
            text = "启动 GX（确认诊断已拍/复制后点）"
            textSize = 15f
        }
        logView = TextView(this).apply {
            textSize = 12f
            setTextColor(0xFFE8E8E8.toInt())
            setBackgroundColor(0xFF101010.toInt())
            setPadding(16, 16, 16, 16)
            text = "正在抓取崩溃日志…"
        }
        val title = TextView(this).apply {
            text = "GX 崩溃诊断屏（本屏不加载 native，绝不会闪退）"
            textSize = 15f
            setTextColor(0xFFFFFFFF.toInt())
            setBackgroundColor(0xFF2A2A2A.toInt())
            setPadding(16, 12, 16, 12)
        }
        val hint = TextView(this).apply {
            text = "下面若显示 FATAL/panic/堆栈：拍照或点复制发回。若空白=上次是正常退出。\n"
            textSize = 12f
            setTextColor(0xFFFFCC66.toInt())
            setPadding(16, 8, 16, 8)
        }

        val btns = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            addView(copyBtn, LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f))
            addView(startBtn, LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f))
        }
        val scroll = ScrollView(this).apply { addView(logView, ViewGroup.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT)) }

        setContentView(LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            addView(title, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT)
            addView(hint, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT)
            addView(btns, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT)
            addView(scroll, LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f))
        })

        copyBtn.setOnClickListener {
            copyToClipboard(logView.text.toString())
            copyBtn.text = "已复制 ✓"
        }
        startBtn.setOnClickListener {
            // 启动真正的宿主前清掉阶段标记，避免下次误读旧崩溃。
            File(filesDir, STAGE_FILE).writeText("launching host\n")
            startActivity(Intent(this, GxHostActivity::class.java))
        }

        // 后台抓日志，避免阻塞 UI。
        ui.post { logView.text = collectDiagnosis() }
    }

    /** 抓 logcat 关键行 + 阶段标记 + Java 崩溃堆栈。 */
    private fun collectDiagnosis(): String {
        val sb = StringBuilder()
        sb.append("===== 崩溃诊断 =====\n")
        sb.append("时间: ${java.text.SimpleDateFormat("yyyy-MM-dd HH:mm:ss").format(java.util.Date())}\n")
        // 1) 阶段标记（最后走到哪一步）
        val stage = File(filesDir, STAGE_FILE)
        if (stage.exists()) {
            sb.append("\n----- 上次启动阶段 -----\n")
            sb.append(stage.readText().take(2000))
        }
        // 2) Java 崩溃堆栈（由 GxHostActivity 的 UncaughtExceptionHandler 落盘）
        val crash = File(filesDir, CRASH_FILE)
        if (crash.exists() && crash.length() > 0) {
            sb.append("\n----- Java 崩溃堆栈 -----\n")
            sb.append(crash.readText().take(6000))
        }
        // 3) logcat FATAL/panic/backtrace（native 崩溃）
        sb.append("\n----- logcat 关键行 -----\n")
        try {
            val proc = Runtime.getRuntime().exec(arrayOf("logcat", "-d", "-t", "500"))
            val reader = BufferedReader(InputStreamReader(proc.inputStream))
            val keep = Regex("FATAL|panic|abort|signal \\d+|backtrace|AndroidRuntime|GxHost|GxNative|libc\\+\\+|goandroid|gox", RegexOption.IGNORE_CASE)
            val lines = mutableListOf<String>()
            reader.use { r ->
                var line: String?
                while (r.readLine().also { line = it } != null) {
                    if (keep.containsMatchIn(line!!)) lines.add(line!!)
                }
            }
            proc.destroy()
            if (lines.isEmpty()) {
                sb.append("(无匹配行；若刚才确实闪退，重启后本屏应能抓到)\n")
            } else {
                sb.append(lines.takeLast(120).joinToString("\n"))
            }
        } catch (t: Throwable) {
            sb.append("logcat 读取失败: ${t.message}\n")
        }
        return sb.toString()
    }

    private fun copyToClipboard(text: String) {
        val cm = getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return
        cm.setPrimaryClip(ClipData.newPlainText("GX crash diag", text))
    }

    companion object {
        const val STAGE_FILE = "gx-stage.txt"
        const val CRASH_FILE = "gx-crash.txt"
    }
}
