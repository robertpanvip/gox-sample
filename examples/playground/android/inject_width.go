//go:build android

package main

// 本文件与 Web 端的 injectCharWidth 对齐：启动时实测编辑器等宽字体的单格
// 宽度并注入编辑器，使 caret 渲染（PrefixWidth）与点击命中（PickColumn）用的
// 字符宽度与文本绘制端一致。
//
// 测量走 Rust glyphon shaping（gx_measure_text_advances），与 V2 绘制端字形
// 同源——测出的 advance 就是真正画到屏幕上的 advance，比旧 Skia CPU 测量更准，
// 且让 Android 彻底去掉 Skia 原生库依赖。
//
// 不注入时编辑器沿用默认 7.83px/13.02px，偏差累积后点击会落到错误的列。

import (
	rustbackend "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-playground/ui"
)

const editorCodeFontStack = "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"

// editorFontWidths 是实测出的编辑器字符宽度：Narrow=ASCII 单格、Wide=CJK 单格。
type editorFontWidths struct {
	Narrow float64
	Wide   float64
}

// measureEditorFontWidths 用 Rust glyphon 实测编辑器等宽字体的单格宽度。
// fontSize 必须与 widgets/editor.gx 里代码行的 font-size=14 一致。
// glyphon shaping 自动处理 CJK 回退，窄/宽字符一次测出（与 V2 绘制同源）。
func measureEditorFontWidths() editorFontWidths {
	const fontSize = 14
	narrow, wide := rustbackend.MeasureEditorAdvances(editorCodeFontStack, fontSize)
	return editorFontWidths{Narrow: narrow, Wide: wide}
}

// injectEditorCharWidth 实测并注入编辑器字符宽度，使 caret 渲染与点击命中
// 的列↔像素换算与 Skia 绘制端一致。必须在首帧渲染前调用。
func injectEditorCharWidth() {
	w := measureEditorFontWidths()
	if w.Narrow > 0 {
		ui.SetCharWidth(w.Narrow)
	}
	if w.Wide > 0 {
		ui.SetWideWidth(w.Wide)
	}
}
