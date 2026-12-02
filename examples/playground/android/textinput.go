//go:build android

package main

// playgroundTextInput 实现能力包的 rbandroid.TextInputSink：把 Kotlin 系统
// IME 经 JNI 转发的 TextInputEvent 映射到编辑器业务（与桌面键盘/虚拟键盘同源）。
// 本包只做事件→业务映射，不碰平台细节。

import (
	rbandroid "github.com/gox-projects/gox-backend/rust/android"
	"github.com/robertpanvip/gox-playground/ui"
)

var _ rbandroid.TextInputSink = (*playgroundTextInput)(nil)

type playgroundTextInput struct{}

func (p *playgroundTextInput) OnTextInput(w *rbandroid.Window, e rbandroid.TextInputEvent) {
	switch e.Kind {
	case rbandroid.TextCommit:
		if e.Text != "" {
			ui.EditorInsert(e.Text)
		}
	case rbandroid.TextDeleteAround:
		// before/after 为待删字符数（UTF-16 单位近似）；逐个退格 + 前删。
		for i := 0; i < e.Arg1; i++ {
			ui.EditorMove(-1, 0)
			ui.EditorDeleteForward()
		}
		for i := 0; i < e.Arg2; i++ {
			ui.EditorDeleteForward()
		}
	case rbandroid.TextKey:
		switch e.Text {
		case "enter":
			ui.EditorNewline()
		case "backspace":
			ui.EditorBackspace()
		case "delete":
			ui.EditorDeleteForward()
		case "left":
			ui.EditorMove(0, -1)
		case "right":
			ui.EditorMove(0, 1)
		case "up":
			ui.EditorMove(-1, 0)
		case "down":
			ui.EditorMove(1, 0)
		case "home":
			ui.EditorKeyHome(false)
		case "end":
			ui.EditorKeyEnd(false)
		case "selectall":
			ui.EditorSelectAll()
		}
	}
	// 文本变更触发重渲染（走帧时钟，下一 vsync 绘制）。
	if gxApp != nil {
		_ = gxApp.Render(func() any { return ui.Playground() })
	}
}
