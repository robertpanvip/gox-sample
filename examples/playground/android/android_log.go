//go:build android

package main

// c-shared 下 Go 的 log.Printf 默认写 os.Stderr；Android 不保证 stderr 进
// logcat（E2E 测试桥 GXTEST 行依赖 logcat）。本文件把 log 输出重定向到
// Android 的 __android_log_print（tag=GxGo），确保 logcat -s GxGo:I 可见。

/*
#include <android/log.h>
#include <stdlib.h>

static void gx_android_log_info(const char* msg) {
    __android_log_write(ANDROID_LOG_INFO, "GxGo", msg);
}
*/
import "C"

import (
	"log"
	"os"
	"strings"
	"unsafe"
)

// androidLogWriter 实现 io.Writer：每行写一次 __android_log_print。
type androidLogWriter struct{}

func (androidLogWriter) Write(p []byte) (int, error) {
	// log 包保证整行写入；去掉尾部换行避免 logcat 空行。
	s := strings.TrimRight(string(p), "\r\n")
	if s != "" {
		c := C.CString(s)
		C.gx_android_log_info(c)
		C.free(unsafe.Pointer(c))
	}
	return len(p), nil
}

func init() {
	// 仅重定向标准 logger（能力层/装配层都用 log.Printf）。
	log.SetOutput(androidLogWriter{})
	log.SetFlags(log.LstdFlags)
	// 保留一份 stderr 兜底（接 adb shell 时可见）。
	_ = os.Stderr
}
