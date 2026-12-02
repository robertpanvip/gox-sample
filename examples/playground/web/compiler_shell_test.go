package main

import (
	"strings"
	"testing"
)

// wrapWithRuntimeShell 的关键语义：
//  1. gxscene2 → gxscene 别名统一（占位名遮蔽保护产生的别名）
//  2. gxapp/gxweb import 注入到已有 import (...) 块
//  3. 无块级 import 时在 package main 后新建 import 块
//  4. 追加运行壳 main()；产物已含 main() 时不重复
//  5. 缺少 package main 时报错

func TestWrapWithRuntimeShell_ImportBlock(t *testing.T) {
	src := `package main

import (
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)

func view() *gxscene.Instance { return nil }
`
	got, err := wrapWithRuntimeShell(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checks := []string{
		`gxapp "github.com/robertpanvip/gox-core/runtime/app"`,
		`gxweb "github.com/gox-projects/gox-backend/web"`,
		"func main() {",
		`gxweb.Open("#preview-target")`,
		"app.Render(func() any { return view() })",
		"select {}",
	}
	for _, c := range checks {
		if !strings.Contains(got, c) {
			t.Errorf("output missing %q\n---\n%s", c, got)
		}
	}
	// 只能有一个 package main
	if strings.Count(got, "package main") != 1 {
		t.Errorf("expected exactly one package main, got %d", strings.Count(got, "package main"))
	}
	// 只能有一个 func main
	if strings.Count(got, "func main(") != 1 {
		t.Errorf("expected exactly one func main, got %d", strings.Count(got, "func main("))
	}
}

func TestWrapWithRuntimeShell_AliasUnify(t *testing.T) {
	src := `package main
import gxscene2 "github.com/robertpanvip/gox-core/runtime/scene"
func view() *gxscene.Instance { return gxscene2.Render(gxscene2.Template{}) }
`
	got, err := wrapWithRuntimeShell(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(got, "gxscene2") {
		t.Errorf("gxscene2 alias not unified:\n%s", got)
	}
	if !strings.Contains(got, "import (") {
		t.Errorf("expected new import block when only single-line import exists:\n%s", got)
	}
	if strings.Count(got, "package main") != 1 {
		t.Errorf("expected one package main, got %d", strings.Count(got, "package main"))
	}
}

func TestWrapWithRuntimeShell_ExistingMain(t *testing.T) {
	src := `package main
import (
	gxscene "github.com/robertpanvip/gox-core/runtime/scene"
)
func view() *gxscene.Instance { return nil }
func main() { println("user main") }
`
	got, err := wrapWithRuntimeShell(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 用户已有 main()，不能重复追加运行壳 main
	if strings.Count(got, "func main(") != 1 {
		t.Errorf("expected user main preserved (one func main), got %d", strings.Count(got, "func main("))
	}
	if !strings.Contains(got, `println("user main")`) {
		t.Errorf("user main body lost:\n%s", got)
	}
}

func TestWrapWithRuntimeShell_MissingPackage(t *testing.T) {
	src := `func view() { return nil }
`
	_, err := wrapWithRuntimeShell(src)
	if err == nil {
		t.Fatal("expected error for missing package main")
	}
	if !strings.Contains(err.Error(), "package main") {
		t.Errorf("error should mention package main, got: %v", err)
	}
}
