package main

import (
	"fmt"
	"strings"
)

// wrapWithRuntimeShell 把 compiler.CompileScene 的 Go 产物补上浏览器运行壳。
// 抽成纯函数便于单测（不依赖 ui.EditorText 全局态）。它只依赖标准库，
// 因此放在无 build tag 的文件里，native go test 也能直接覆盖。
func wrapWithRuntimeShell(goSource string) (string, error) {
	body := strings.ReplaceAll(goSource, "gxscene2", "gxscene")

	// 注入运行壳 import。优先塞进已有的 `import (` 块；否则在 package 后新建块。
	shellImports := "\tgxapp \"github.com/robertpanvip/gox-core/runtime/app\"\n" +
		"\tgxweb \"github.com/gox-projects/gox-backend/web\"\n"
	if idx := strings.Index(body, "import ("); idx >= 0 {
		open := idx + len("import (")
		body = body[:open] + "\n" + shellImports + body[open:]
	} else if pkg := strings.Index(body, "package main"); pkg >= 0 {
		end := pkg + len("package main")
		body = body[:end] + "\n\nimport (\n" + shellImports + ")" + body[end:]
	} else {
		return "", fmt.Errorf("GX 编译产物缺少 package main")
	}

	// 产物已自带 main() 时不重复追加（部分编译入口会生成）。
	if !strings.Contains(body, "func main(") {
		body += `

func main() {
	win, err := gxweb.Open("#preview-target")
	if err != nil { return }
	app, err := gxapp.OpenWith(gxapp.WindowConfig{Title: "preview", Backend: "web"}, win)
	if err != nil { return }
	app.SetUIExecutor(win)
	app.SetFrameClock(win.FrameClock())
	app.Render(func() any { return view() })
	go app.Run()
	select {}
}
`
	}
	return body, nil
}
