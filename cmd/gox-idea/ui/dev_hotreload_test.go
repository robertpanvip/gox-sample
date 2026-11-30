package ui

import (
	"testing"
)

// ---- DEV 热更新：状态 / 外部编辑灌入 / 软失败 ----

// resetDevForTest 隔离 DEV 相关全局状态，避免测试间互相污染。
func resetDevForTest(t *testing.T) {
	t.Helper()
	SetDevMode(false)
	ClearDevError()
	CloseAllTabs()
	runInstance = nil
	runErr = ""
	t.Cleanup(func() {
		SetDevMode(false)
		ClearDevError()
		CloseAllTabs()
		runInstance = nil
		runErr = ""
	})
}

func TestDevModeState(t *testing.T) {
	resetDevForTest(t)
	if IsDevMode() {
		t.Fatal("初始应非 DEV 模式")
	}
	SetDevMode(true)
	if !IsDevMode() {
		t.Fatal("SetDevMode(true) 后应为 DEV 模式")
	}
	info := RunInfo()
	if len(info) < 5 || info[:5] != "[DEV " {
		t.Fatalf("DEV 模式下状态栏应带 [DEV] 前缀, got %q", info)
	}
	SetDevMode(false)
	if IsDevMode() {
		t.Fatal("SetDevMode(false) 后应退出 DEV 模式")
	}
}

// TestApplyExternalEdit 验证外部编辑器改动能灌入当前标签，
// 且非当前文件 / 内容无变化时正确忽略（避免空转触发热更新）。
func TestApplyExternalEdit(t *testing.T) {
	resetDevForTest(t)
	OpenTab("demo.gx", "/tmp/demo.gx", "sig x = 1\n")

	// 内容无变化：不应用。
	if ApplyExternalEdit("/tmp/demo.gx", "sig x = 1\n") {
		t.Fatal("内容相同不应触发灌入")
	}

	// 当前文件改动：应用，编辑器与 tabSources 都更新。
	newSrc := "sig x = 2\n// 外部改动\n"
	if !ApplyExternalEdit("/tmp/demo.gx", newSrc) {
		t.Fatal("当前文件改动应应用")
	}
	if got := EditorText(); got != newSrc {
		t.Fatalf("编辑器应载入外部新内容, got %q", got)
	}
	if got := tabSources["demo.gx"]; got != newSrc {
		t.Fatalf("tabSources 应同步更新, got %q", got)
	}
	// 切走再切回不应被旧缓存覆盖。
	OpenTab("other.gx", "/tmp/other.gx", "other\n")
	SwitchTab("demo.gx")
	if got := EditorText(); got != newSrc {
		t.Fatalf("切回后应保留外部新内容, got %q", got)
	}
}

func TestApplyExternalEditIgnoresOtherFile(t *testing.T) {
	resetDevForTest(t)
	OpenTab("demo.gx", "/tmp/demo.gx", "sig x = 1\n")
	before := EditorText()
	// 非当前标签的文件改动：忽略。
	if ApplyExternalEdit("/tmp/other.gx", "changed\n") {
		t.Fatal("非当前文件不应灌入")
	}
	if got := EditorText(); got != before {
		t.Fatalf("非当前文件改动不应影响编辑器, got %q", got)
	}
}

func TestActiveTabDiskPath(t *testing.T) {
	resetDevForTest(t)
	if got := ActiveTabDiskPath(); got != "" {
		t.Fatalf("无标签时路径应为空, got %q", got)
	}
	OpenTab("demo.gx", "/tmp/demo.gx", "x\n")
	if got := ActiveTabDiskPath(); got != "/tmp/demo.gx" {
		t.Fatalf("应返回当前标签磁盘路径, got %q", got)
	}
	// 示例（无 path）标签返回空。
	OpenTab("sample.gx", "", "y\n")
	if got := ActiveTabDiskPath(); got != "" {
		t.Fatalf("无路径标签应返回空, got %q", got)
	}
}

// TestSetRunSoftErrorKeepsPreview 验证软失败不清空上次成功预览
// （DEV 打字途中语法残缺不闪回预编译 demo）。
func TestSetRunSoftErrorKeepsPreview(t *testing.T) {
	resetDevForTest(t)
	// 造一个非 nil 的预览哨兵：用现有 demo 树。
	runInstance = demoPreview()
	SetRunSoftError("语法错误")
	if runInstance == nil {
		t.Fatal("软失败不应清空 runInstance")
	}
	if runErr == "" {
		t.Fatal("软失败应记录错误文本")
	}
	ClearDevError()
	runInstance = nil
	runErr = ""
}
