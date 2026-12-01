//go:build android

package main

// 诊断版辅助：把启动日志和崩溃原因写到外部存储，绕开 logcat（用户抓不到）。
// 文件落在 /sdcard/Download/ 下，小米文件管理器「下载」目录可见。

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

var (
	diagFile   *os.File
	diagPath   string
	diagInited bool
)

// diagInit 初始化诊断文件，把 log 同时输出到 logcat 和文件。幂等：JNI 的
// nativeInit / nativeSurfaceCreated 都会调，只真正初始化一次。
func diagInit() {
	if diagInited {
		return
	}
	diagInited = true
	candidates := []string{
		// 应用私有目录：targetSdk34 下无需存储权限，必定可写（首选）。
		"/sdcard/Android/data/com.gox.gxhost/files/gx-diag.log",
		"/storage/emulated/0/Android/data/com.gox.gxhost/files/gx-diag.log",
		// 公共下载目录：老设备可见，新设备需 WRITE_EXTERNAL_STORAGE。
		"/sdcard/Download/gx-diag.log",
		"/storage/emulated/0/Download/gx-diag.log",
		"/data/data/com.gox.gxhost/files/gx-diag.log",
	}
	for _, p := range candidates {
		_ = os.MkdirAll(filepath.Dir(p), 0755)
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			diagFile = f
			diagPath = p
			break
		}
	}
	// 同时写 logcat（androidLogWriter）、stderr 和外部文件；黑屏时 UI 画不出，
	// 用户可直接把 /sdcard/Download/gx-diag.log 发出来。
	writers := []io.Writer{androidLogWriter{}, os.Stderr}
	if diagFile != nil {
		writers = append(writers, diagFile)
	}
	log.SetOutput(io.MultiWriter(writers...))
	log.Printf("===== GX 诊断启动 %s =====", time.Now().Format("2006-01-02 15:04:05"))
	if diagPath != "" {
		log.Printf("诊断文件: %s", diagPath)
	} else {
		log.Printf("警告: 无法创建诊断文件，仅 logcat 可用")
	}
	diagFlush()
}

func diagFlush() {
	if diagFile != nil {
		_ = diagFile.Sync()
	}
}

// diagRecover 在 defer 中捕获 Go 层 panic 并写堆栈。
func diagRecover(where string) {
	if r := recover(); r != nil {
		log.Printf("!!! PANIC in %s: %v", where, r)
		log.Printf("堆栈:\n%s", debug.Stack())
		diagFlush()
	}
}
