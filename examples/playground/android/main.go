//go:build android

package main

// GX Playground —— Android 端装配（Kotlin 薄宿主接入）。
//
// 迁移后平台事件源不再是 golang.org/x/mobile 的 app.Main（NativeActivity），
// 而是 Kotlin GameActivity + SurfaceView：生命周期/size/paint/touch/IME 经
// JNI 正向入口（jni_export.go 的 Java_com_gox_gxhost_GxNative_*）转发进来；
// 帧唤醒反向走 JNI upcall（jni_upcall.c）→ Kotlin Choreographer。
//
// 本文件只负责装配 gxapp 链、持有全局 App/Window、实现 TouchSink/TextInputSink，
// 业务代码仍是三端共用的 ui.Playground()。能力与渲染由 gx-backend-android 提供。
//
// 装配形态（与桌面一致）：
//	handle := gxapp.Use(rbandroid.NewBackend())
//	app, _ := handle.Render(func() any { return ui.Playground() }, cfg)
//	win := handle.WindowOf(app).(*rbandroid.Window)
//	app.SetFrameClock(win.FrameClock())

import (
	"fmt"
	"log"
	"time"

	rbandroid "github.com/gox-projects/gox-backend/rust/android"
	gxapp "github.com/robertpanvip/gox-core/runtime/app"
	"github.com/robertpanvip/gox-core/widgets"
	"github.com/robertpanvip/gox-playground/ui"
	"github.com/robertpanvip/gox-playground/ui/interp"
)

var (
	gxWin  *rbandroid.Window
	gxApp  *gxapp.App
	host   *gxapp.Handle
	setUp  bool
	lastW  int
	lastH  int
	lastDpr float32
)

// initGX 装配整条链（由 JNI 的 nativeInit 调用，Go 侧幂等）。
func initGX() error {
	if setUp && gxWin != nil {
		return nil
	}
	log.Printf("setup: step1 NewBackend")
	handle := gxapp.Use(rbandroid.NewBackend())
	host = handle
	lw, lh := 1080, 720
	if lastW > 0 && lastH > 0 {
		dpr := lastDpr
		if dpr <= 0 {
			dpr = 1
		}
		lw, lh = int(float32(lastW)/dpr), int(float32(lastH)/dpr)
	}

	log.Printf("setup: step2 Render (lw=%d lh=%d)", lw, lh)
	gxa, err := handle.Render(func() any { return ui.Playground() }, gxapp.WindowConfig{
		Title: "GX Playground (Android)", Width: lw, Height: lh,
	})
	if err != nil {
		return fmt.Errorf("Render: %w", err)
	}
	log.Printf("setup: step3 Render OK, WindowOf")
	gxApp = gxa
	win := handle.WindowOf(gxa).(*rbandroid.Window)
	gxWin = win

	// 帧时钟 + paint 唤醒：帧调度由能力包 owns，唤醒经 JNI upcall → Choreographer。
	win.SetWakePaint(requestFrameUpcall)
	rbandroid.SetClipboard(clipboardUpcall)
	gxa.SetFrameClock(win.FrameClock())
	win.SetTouchSink(&playgroundTouch{})
	win.SetTextInputSink(&playgroundTextInput{})

	if lastW > 0 && lastH > 0 {
		win.OnSize(lastW, lastH, lastDpr)
	}

	// 触屏端布局前置：首帧按真实视口渲染紧凑布局（虚拟键盘保留但可切换系统 IME）。
	ui.SetKeyboardEnabled(true)
	ui.SetViewport(lw, lh)

	// Run 解释器接内置终端面板（与桌面/网页同源）。
	interp.SetOutput(ui.ConsolePrint)
	ui.SetRunHandler(func() {
		ui.ConsoleMark("Run")
		res, err := interp.Interpret(ui.EditorText())
		if err != nil {
			ui.ConsolePrint("运行错误: " + err.Error() + "\n")
			ui.SetRunResult(nil, err.Error())
		} else {
			ui.SetRunResult(res.Instance, "")
		}
		if rerr := gxa.Render(func() any { return ui.Playground() }); rerr != nil {
			ui.SetRunResult(nil, "重渲染失败: "+rerr.Error())
		}
	})

	// 主题切换（与桌面同源）。
	ui.SetThemeHandler(func(light bool) {
		if light {
			widgets.SetTheme(widgets.LightTheme)
		} else {
			widgets.SetTheme(widgets.DarkTheme)
		}
		if rerr := gxa.Render(func() any { return ui.Playground() }); rerr != nil {
			log.Printf("主题重渲染失败: %v", rerr)
		}
	})

	// 诊断按钮：注入取诊断串的回调（渲染路径/DPR + wgpu GPU 探测详情）。
	ui.SetDiagHandler(func() string { return gxWin.FullDiag() })
	// 诊断弹窗"一键复制"：经 JNI upcall 写入 Android 系统剪贴板。
	ui.SetCopyHandler(func(text string) error { return gxWin.CopyToClipboard(text) })

	injectEditorCharWidth()
	ui.LoadSample(0)
	if rerr := gxa.Render(func() any { return ui.Playground() }); rerr != nil {
		return fmt.Errorf("初始重渲染: %w", rerr)
	}
	setUp = true
	log.Printf("setup: 全部完成")

	// E2E 测试桥：周期输出 UI 状态与可点元素坐标（logcat，桥脚本消费）。
	go func() {
		lastDiag := ""
		for {
			time.Sleep(1500 * time.Millisecond)
			if gxApp == nil || gxWin == nil {
				continue
			}
			log.Printf("GXTEST state %s", ui.TestSnapshot())
			log.Printf("GXTEST dpr %v", gxWin.Dpr())
			log.Printf("GXTEST elems %s", gxWin.TestElements())
			lw, lh := gxWin.LogicalSize()
			pw, ph := gxWin.PhysSize()
			diag := fmt.Sprintf("%s dpr=%.2f %dx%d>%dx%d",
				gxWin.RenderPath(), gxWin.Dpr(), pw, ph, lw, lh)
			if diag != lastDiag {
				lastDiag = diag
				ui.SetDiagText(diag)
				if rerr := gxApp.Render(func() any { return ui.Playground() }); rerr != nil {
					log.Printf("diagnostic 重渲染失败: %v", rerr)
				}
			}
		}
	}()
	return nil
}

// main 是 c-shared 要求的空入口（生命周期完全由 Kotlin 宿主经 JNI 驱动）。
func main() {}

var _ = log.Printf
