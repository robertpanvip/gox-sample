package com.gox.gxhost

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * E2E 测试入口：绕过 UI 直接注入命令，供 adb 驱动。
 *
 * 用法：
 *   adb shell am broadcast -a com.gox.gxhost.E2E --es cmd state
 *   adb shell am broadcast -a com.gox.gxhost.E2E --es cmd "diag"
 *
 * Go 侧 nativeE2ECommand 打印 GXTEST state/elems 到 logcat，
 * scripts/e2e/playground_android.py 消费这些行判定用例。
 *
 * 注意：Android 8+ 对隐式广播有限制，但显式 -a action 的广播在应用处于
 * 前台/调试时可达；E2E 场景由测试脚本保证应用已启动。
 */
class GxE2EReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ACTION) return
        val cmd = intent.getStringExtra("cmd") ?: "state"
        Log.i(TAG, "E2E cmd: $cmd")
        try {
            GxNative.nativeE2ECommand(cmd)
        } catch (t: Throwable) {
            Log.e(TAG, "E2E 失败: ${t.message}", t)
        }
    }

    companion object {
        const val ACTION = "com.gox.gxhost.E2E"
        private const val TAG = "GxE2EReceiver"
    }
}
