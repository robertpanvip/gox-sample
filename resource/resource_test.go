package resource

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func TestResolveBasic(t *testing.T) {
	Reset()
	dir := t.TempDir()
	if err := Mount("icons", dir); err != nil {
		t.Fatalf("Mount: %v", err)
	}
	got, err := Resolve("res://icons/house.svg")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	want := filepath.Join(dir, "house.svg")
	if got != want {
		t.Fatalf("Resolve = %q, want %q", got, want)
	}
	// 子目录 + 大小写不敏感 namespace + 大写 scheme
	got, err = Resolve("RES://ICONS/sub/nested.svg")
	if err != nil {
		t.Fatalf("Resolve upper: %v", err)
	}
	if want := filepath.Join(dir, "sub", "nested.svg"); got != want {
		t.Fatalf("Resolve upper = %q, want %q", got, want)
	}
}

func TestResolveRelativeMount(t *testing.T) {
	Reset()
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base) // Go 1.24+：测试结束自动还原 cwd
	if err := Mount("imgs", "./assets"); err != nil {
		t.Fatalf("Mount rel: %v", err)
	}
	got, err := Resolve("res://imgs/logo.png")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "assets", "logo.png"); got != want {
		t.Fatalf("relative mount resolve = %q, want %q", got, want)
	}
}

func TestResolvePassThrough(t *testing.T) {
	Reset()
	for _, ref := range []string{
		"./local.png",
		"/abs/path.svg",
		"data:image/png;base64,AAAA",
		"https://example.com/a.png",
		"",
	} {
		got, err := Resolve(ref)
		if err != nil {
			t.Fatalf("Resolve(%q) unexpected err: %v", ref, err)
		}
		if got != ref {
			t.Fatalf("Resolve(%q) = %q, want passthrough", ref, got)
		}
		if s := Src(ref); s != ref {
			t.Fatalf("Src(%q) = %q, want passthrough", ref, s)
		}
	}
}

func TestResolveErrors(t *testing.T) {
	Reset()
	dir := t.TempDir()
	if err := Mount("icons", dir); err != nil {
		t.Fatal(err)
	}
	bad := []string{
		"res://unmounted/a.svg", // 未挂载
		"res://icons",           // 缺路径
		"res://icons/",          // 空路径
		"res:///a.svg",          // 缺 namespace
	}
	for _, ref := range bad {
		if _, err := Resolve(ref); err == nil {
			t.Fatalf("Resolve(%q) should error", ref)
		}
	}
}

func TestPathTraversalRejected(t *testing.T) {
	Reset()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "icons"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := Mount("icons", filepath.Join(dir, "icons")); err != nil {
		t.Fatal(err)
	}
	// 用 .. 试图逃出挂载目录
	for _, ref := range []string{
		"res://icons/../secret.svg",
		"res://icons/sub/../../secret.svg",
		"res://icons/..\\secret.svg", // 反斜杠归一后也必须拒绝
	} {
		if _, err := Resolve(ref); err == nil {
			t.Fatalf("Resolve(%q) should reject traversal", ref)
		}
		if s := Src(ref); s != ref {
			t.Fatalf("Src(%q) should passthrough on error, got %q", ref, s)
		}
	}
}

func TestReadOpenExists(t *testing.T) {
	Reset()
	dir := t.TempDir()
	svg := `<svg xmlns="http://www.w3.org/2000/svg"></svg>`
	writeFile(t, dir, "house.svg", svg)
	if err := Mount("icons", dir); err != nil {
		t.Fatal(err)
	}
	ref := "res://icons/house.svg"
	if !Exists(ref) {
		t.Fatal("Exists should be true")
	}
	b, err := Read(ref)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(b) != svg {
		t.Fatalf("Read = %q", b)
	}
	r, err := Open(ref)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != svg {
		t.Fatalf("Open content = %q", got)
	}
	if Exists("res://icons/missing.svg") {
		t.Fatal("missing file should not exist")
	}
	if Exists("res://unmounted/a.svg") {
		t.Fatal("unmounted ref should not exist")
	}
}

func TestMountValidation(t *testing.T) {
	Reset()
	t.Run("empty namespace", func(t *testing.T) {
		if err := Mount("", t.TempDir()); err == nil {
			t.Fatal("empty namespace should error")
		}
	})
	t.Run("namespace with separator", func(t *testing.T) {
		if err := Mount("a/b", t.TempDir()); err == nil {
			t.Fatal("namespace with slash should error")
		}
	})
	t.Run("missing dir", func(t *testing.T) {
		if err := Mount("imgs", filepath.Join(t.TempDir(), "nope")); err == nil {
			t.Fatal("missing dir should error")
		}
	})
	t.Run("file is not dir", func(t *testing.T) {
		p := writeFile(t, t.TempDir(), "f.txt", "x")
		if err := Mount("imgs", p); err == nil {
			t.Fatal("file path should error")
		}
	})
	t.Run("overwrite", func(t *testing.T) {
		a, b := t.TempDir(), t.TempDir()
		if err := Mount("imgs", a); err != nil {
			t.Fatal(err)
		}
		if err := Mount("imgs", b); err != nil {
			t.Fatal(err)
		}
		got, _ := Resolve("res://imgs/x.png")
		if got != filepath.Join(b, "x.png") {
			t.Fatalf("overwrite mount resolve = %q", got)
		}
	})
}

func TestUnmountAndReset(t *testing.T) {
	Reset()
	dir := t.TempDir()
	if err := Mount("icons", dir); err != nil {
		t.Fatal(err)
	}
	Unmount("ICONS") // 大小写不敏感
	if _, err := Resolve("res://icons/a.svg"); err == nil {
		t.Fatal("unmounted namespace should error")
	}
	if err := Mount("imgs", dir); err != nil {
		t.Fatal(err)
	}
	Reset()
	if _, err := Resolve("res://imgs/a.png"); err == nil {
		t.Fatal("reset should clear all mounts")
	}
}

func TestURL(t *testing.T) {
	cases := []struct{ ns, path, want string }{
		{"icons", "house.svg", "res://icons/house.svg"},
		{"imgs", "sub/logo.png", "res://imgs/sub/logo.png"},
		{"imgs", "/logo.png", "res://imgs/logo.png"},
		{"imgs", `sub\logo.png`, "res://imgs/sub/logo.png"},
	}
	for _, c := range cases {
		if got := URL(c.ns, c.path); got != c.want {
			t.Fatalf("URL(%q,%q) = %q, want %q", c.ns, c.path, got, c.want)
		}
	}
	// 往返：URL 生成的引用能被 Resolve 还原
	Reset()
	dir := t.TempDir()
	if err := Mount("icons", dir); err != nil {
		t.Fatal(err)
	}
	ref := URL("icons", "sub/a.svg")
	got, err := Resolve(ref)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, filepath.Join("sub", "a.svg")) {
		t.Fatalf("round trip path = %q", got)
	}
}
