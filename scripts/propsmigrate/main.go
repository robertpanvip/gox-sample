// Command propsmigrate 把 GX 重建产物里遗留的
//   widgets.Xxx(gxscene.Props{...})
// 迁移为 gox-core 强类型 struct props：
//   widgets.Xxx(widgets.XxxProps{Field: Signal.New(...)/Signal.Computed(...)})
//
// 背景：gox-sample 只入库 .gx，编译产物 .go 由 scripts/rebuild_generated.sh
// 调用 gox build 重建。gox 编译器只扫描同目录 .gx 拿到组件契约，拿不到
// gox-core/widgets 的 struct props 定义，因此 widgets.Text(gxscene.Props{...})
// 会原样保留，与已迁移到强类型 props 的 widgets 签名冲突，go build 类型失败。
// 本工具在重建之后跑一次，把这类调用转成最新写法，使 clone 后一键重建即可编译。
//
// 用法：go run ./scripts/propsmigrate <file.go> [file.go ...]
// 只处理映射表内的组件；其它调用原样保留。幂等：已是 XxxProps 的不会再动。
package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"strconv"
	"strings"
)

// signalAlias 是当前文件里 signal 包的引用别名。重建产物惯用 "Signal"，
// 手写源码惯用 "signal"。迁移时按探测结果生成 <alias>.New / <alias>.Computed，
// 保证两种写法都能编译。每个文件迁移前由 detectSignalAlias 刷新。
var signalAlias = "Signal"

// needSignalImport 表示源文件原本没有 import signal 包，迁移生成了 Signal.* 后
// 需要补上 import。detectSignalAlias 探测不到时置 true。
var needSignalImport bool

// detectSignalAlias 从 import 段探测 signal 包别名：显式别名优先，
// 否则取包路径末段（signal），探测不到时回退默认值 "Signal" 并标记需补 import。
func detectSignalAlias(f *ast.File) string {
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path.Base(p) != "signal" {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return "signal"
	}
	needSignalImport = true
	return "Signal"
}

// addSignalImport 在已 parse 的文件上补入 Signal 包 import。
// 复用已有的 import GenDecl（有括号块则加一行，否则新建一个），保证 format 输出正确。
func addSignalImport(f *ast.File) {
	const sigPath = "github.com/robertpanvip/gox-core/runtime/signal"
	spec := &ast.ImportSpec{
		Name: ast.NewIdent(signalAlias),
		Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(sigPath)},
	}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		if gd.Lparen.IsValid() {
			gd.Specs = append(gd.Specs, spec)
		} else {
			// 单条 import（无括号）：转成括号块。
			gd.Lparen = token.Pos(1)
			gd.Rparen = token.Pos(2)
			gd.Specs = append(gd.Specs, spec)
		}
		f.Imports = append(f.Imports, spec)
		return
	}
	// 完全没有 import 段：新建一个 GenDecl 放到最前。
	gd := &ast.GenDecl{Tok: token.IMPORT, Lparen: token.Pos(1), Rparen: token.Pos(2), Specs: []ast.Spec{spec}}
	f.Decls = append([]ast.Decl{gd}, f.Decls...)
	f.Imports = append(f.Imports, spec)
}

// compFieldTypes: 组件名 → (Props 类型名, 字段名 → 字段类型)。
// 字段类型来自 gox-core/widgets 的 *Props struct 定义：
//   sigSig = Signal.Signal[T]（T 为 string/int/bool/*TerminalState）
//   handler = gxscene.Handler（直接透传，不包 Signal）
//   raw     = 已是实例/指针等值（按 Signal.New 包源信号）
var compFieldTypes = map[string]struct {
	props  string
	fields map[string]string
}{
	"Alert":       {"AlertProps", map[string]string{"title": "string", "message": "string", "tone": "string", "width": "string"}},
	"Badge":       {"BadgeProps", map[string]string{"label": "string", "tone": "string", "dot": "bool"}},
	"Button":      {"ButtonProps", map[string]string{"label": "string", "variant": "string", "width": "string", "height": "string", "icon": "string", "on-click": "handler"}},
	// Children 是非 Signal 的子实例槽：旧 scene.Props 里是 func() any getter，迁移时取其 return 表达式。
	"Card":        {"CardProps", map[string]string{"title": "string", "width": "string", "padding": "plain", "tone": "string", "children": "children"}},
	"Divider":     {"DividerProps", map[string]string{"width": "string"}},
	"EmptyState":  {"EmptyStateProps", map[string]string{"icon": "string", "title": "string", "description": "string", "width": "string"}},
	"Heading":     {"HeadingProps", map[string]string{"value": "string", "level": "int", "tone": "string"}},
	"Input":       {"InputProps", map[string]string{"id": "string", "value": "string", "placeholder": "string", "width": "string", "tone": "string", "icon": "string", "on-input": "handler"}},
	"Progress":    {"ProgressProps", map[string]string{"value": "int", "width": "string", "tone": "string", "label": "string"}},
	"Skeleton":    {"SkeletonProps", map[string]string{"tone": "string", "width": "string", "height": "string", "radius": "string"}},
	"Stat":        {"StatProps", map[string]string{"value": "string", "label": "string", "delta": "string", "tone": "string", "width": "string"}},
	"Tag":         {"TagProps", map[string]string{"label": "string", "tone": "string", "outline": "bool"}},
	"Terminal":    {"TerminalProps", map[string]string{"state": "raw", "height": "string", "title": "string"}},
	"Text":        {"TextProps", map[string]string{"value": "string", "tone": "string", "size": "string", "weight": "string", "align": "string"}},
}

// allFields: 组件的全部字段（含顺序），用于补缺失字段的零值。
// 顺序与 gox-core struct 定义一致，保证产物形态稳定、可比对。
var allFields = map[string][]string{
	"Alert":      {"title", "message", "tone", "width"},
	"Badge":      {"label", "tone", "dot"},
	"Button":     {"label", "variant", "width", "height", "icon", "on-click"},
	"Card":       {"title", "width", "padding", "tone", "children"},
	"Divider":    {"width"},
	"EmptyState": {"icon", "title", "description", "width"},
	"Heading":    {"value", "level", "tone"},
	"Input":      {"id", "value", "placeholder", "width", "tone", "icon", "on-input"},
	"Progress":   {"value", "width", "tone", "label"},
	"Skeleton":   {"tone", "width", "height", "radius"},
	"Stat":       {"value", "label", "delta", "tone", "width"},
	"Tag":        {"label", "tone", "outline"},
	"Terminal":   {"state", "height", "title"},
	"Text":       {"value", "tone", "size", "weight", "align"},
}

// normalizeKey 把源码里的驼峰 key（onInput/onClick）归一化为映射表用的连字符
// 形式（on-input/on-click）；已是连字符或全小写的原样返回。
func normalizeKey(key string) string {
	var b strings.Builder
	for i, r := range key {
		if r >= 'A' && r <= 'Z' && i > 0 {
			b.WriteByte('-')
			b.WriteByte(byte(r - 'A' + 'a'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func goField(key string) string {
	parts := strings.Split(key, "-")
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "")
}

// exprText 把 ast 表达式渲染回源码文本（供构造新表达式）。
func exprText(fset *token.FileSet, e ast.Expr) string {
	var b strings.Builder
	if err := format.Node(&b, fset, e); err != nil {
		return ""
	}
	return b.String()
}

// isAnyGetterSig: 判断函数字面量签名是否为 func() any（无参、单一 any 返回值）。
// 不约束函数体——记为 getter 变量时函数体可有 if/return 等多条语句。
func isAnyGetterSig(fd *ast.FuncLit) bool {
	if fd.Type == nil || fd.Type.Results == nil || len(fd.Type.Results.List) != 1 {
		return false
	}
	if fd.Type.Params != nil && len(fd.Type.Params.List) > 0 {
		return false
	}
	t := exprText(token.NewFileSet(), fd.Type.Results.List[0].Type)
	return t == "any" || t == "interface{}"
}

// unwrapFuncAny: 识别 func() any { return EXPR }，返回 (EXPR, true)。
// 仅用于字面量值的解包——要求函数体恰为一条 return。
func unwrapFuncAny(fd *ast.FuncLit) (ast.Expr, bool) {
	if !isAnyGetterSig(fd) {
		return nil, false
	}
	if len(fd.Body.List) != 1 {
		return nil, false
	}
	rs, ok := fd.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(rs.Results) != 1 {
		return nil, false
	}
	return rs.Results[0], true
}

// wrapValue 按字段类型把旧值包成 Signal 表达式。
// getterIdents 是当前函数内被赋值为 func() any 的局部变量名——它们本身就是
// 动态 getter，需转成 Signal.Computed(func() T { return ident() })。
func wrapValue(fset *token.FileSet, typ string, v ast.Expr, getterIdents map[string]bool) string {
	// handler 是 scene.Handler：旧值 func() any { return scene.Handler(...) } 取其 return 表达式。
	// plain 是非 Signal 的字面量字段（如 CardProps.Padding string），直接透传。
	if typ == "handler" {
		if fd, ok := v.(*ast.FuncLit); ok {
			if inner, ok := unwrapFuncAny(fd); ok {
				return exprText(fset, inner)
			}
		}
		return exprText(fset, v)
	}
	if typ == "plain" {
		return exprText(fset, v)
	}
	// children 是 *scene.Instance 子槽：旧 getter func() any { return EXPR } 取其 return 表达式。
	if typ == "children" {
		if fd, ok := v.(*ast.FuncLit); ok {
			if inner, ok := unwrapFuncAny(fd); ok {
				return exprText(fset, inner)
			}
		}
		return exprText(fset, v)
	}
	src := exprText(fset, v)
	if fd, ok := v.(*ast.FuncLit); ok {
		if inner, ok := unwrapFuncAny(fd); ok {
			return fmt.Sprintf("%s.Computed(func() %s { return %s })", signalAlias, typ, exprText(fset, inner))
		}
	}
	// 标识符指向一个 func() any getter 变量：any 需按字段类型断言
	if id, ok := v.(*ast.Ident); ok && getterIdents[id.Name] {
		if typ == "string" || typ == "int" || typ == "bool" {
			return fmt.Sprintf("%s.Computed(func() %s { return %s().(%s) })", signalAlias, typ, id.Name, typ)
		}
		return fmt.Sprintf("%s.Computed(func() %s { return %s() })", signalAlias, typ, id.Name)
	}
	return fmt.Sprintf("%s.New(%s)", signalAlias, src)
}

// zeroValue 按字段类型给出零值文本。
func zeroValue(typ string) string {
	switch typ {
	case "bool":
		return "false"
	case "int":
		return "0"
	case "handler":
		return "nil"
	case "raw":
		return "nil"
	case "children":
		return "nil"
	default:
		return `""`
	}
}

// convertCall 返回迁移后的新调用表达式文本；若不是目标调用返回 ("", false)。
func convertCall(fset *token.FileSet, call *ast.CallExpr, getterIdents map[string]bool) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "widgets" {
		return "", false
	}
	comp := sel.Sel.Name
	meta, known := compFieldTypes[comp]
	if !known {
		return "", false
	}
	if len(call.Args) != 1 {
		return "", false
	}
	lit, ok := call.Args[0].(*ast.CompositeLit)
	if !ok {
		return "", false
	}
	// 必须是 scene.Props{...} 或旧名 gxscene.Props{...}
	// （包名去 gx 前缀重构后产物用 scene，旧产物可能仍写 gxscene，两者都要迁移）。
	lt, ok := lit.Type.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	lp, ok := lt.X.(*ast.Ident)
	if !ok || (lp.Name != "scene" && lp.Name != "gxscene") || lt.Sel.Name != "Props" {
		return "", false
	}

	// key → 值文本
	vals := map[string]string{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := stringLit(kv.Key)
		if !ok {
			continue
		}
		// 源码用驼峰（onInput/onClick），映射表用连字符（on-input/on-click）；统一归一化。
		key = normalizeKey(key)
		ft, exists := meta.fields[key]
		if !exists {
			continue
		}
		vals[key] = wrapValue(fset, ft, kv.Value, getterIdents)
	}

	var parts []string
	for _, key := range allFields[comp] {
		v, ok := vals[key]
		if !ok {
			// 缺失字段补零值：非 Signal 字段（handler/raw/plain/children）直接零值，其余 Signal.New(零值)
			ft := meta.fields[key]
			if ft == "handler" || ft == "raw" || ft == "plain" || ft == "children" {
				v = zeroValue(ft)
				// CardProps.Padding 文档默认 16；旧 scene.Props 版本由组件兜底，
				// 强类型实现直接用 props.Padding，缺失时须显式补默认值以维持布局。
				if comp == "Card" && key == "padding" {
					v = `"16"`
				}
			} else {
				v = fmt.Sprintf("%s.New(%s)", signalAlias, zeroValue(ft))
			}
		}
		parts = append(parts, goField(key)+": "+v)
	}
	return fmt.Sprintf("widgets.%s(widgets.%s{%s})", comp, meta.props, strings.Join(parts, ", ")), true
}

func stringLit(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	return s, err == nil
}

// gettersIn 收集 body 内所有「被赋值为 func() any」的局部变量名。
// GX 产物用 func() any 表示动态 getter；这类变量传给强类型 props 时必须
// 转成 Signal.Computed(func() T { return v() })，而非 Signal.New(v)。
func gettersIn(fset *token.FileSet, body *ast.BlockStmt) map[string]bool {
	out := map[string]bool{}
	if body == nil {
		return out
	}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, rhs := range assign.Rhs {
			if fd, ok := rhs.(*ast.FuncLit); ok {
				if isAnyGetterSig(fd) {
					for _, lhs := range assign.Lhs {
						if id, ok := lhs.(*ast.Ident); ok {
							out[id.Name] = true
						}
					}
				}
			}
		}
		return true
	})
	return out
}

// migrateOnce 执行一轮迁移，返回本轮替换数。
func migrateOnce(path string) (int, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	signalAlias = "Signal"
	needSignalImport = false
	signalAlias = detectSignalAlias(f)

	// 每个函数体的 getter 变量集合。key 为函数体左花括号偏移，value 为函数名集合，
	// 并记录函数体范围以便按调用点归属。
	type scope struct {
		start, end int
		getters    map[string]bool
	}
	var scopes []scope
	collectScope := func(body *ast.BlockStmt) {
		if body == nil {
			return
		}
		scopes = append(scopes, scope{
			start:   fset.Position(body.Lbrace).Offset,
			end:     fset.Position(body.Rbrace).Offset,
			getters: gettersIn(fset, body),
		})
	}
	for _, d := range f.Decls {
		switch fn := d.(type) {
		case *ast.FuncDecl:
			collectScope(fn.Body)
		case *ast.GenDecl:
			for _, spec := range fn.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, v := range vs.Values {
						if fd, ok := v.(*ast.FuncLit); ok {
							collectScope(fd.Body)
						}
					}
				}
			}
		}
	}

	gettersAt := func(call *ast.CallExpr) map[string]bool {
		off := fset.Position(call.Pos()).Offset
		// 合并所有包含调用点的 scope（外层 → 内层）：getter 变量常定义在外层函数，
		// 而调用点在 JSX 生成的 func() any 字面量里，只看最近 scope 会漏。
		out := map[string]bool{}
		for _, s := range scopes {
			if off >= s.start && off <= s.end {
				for k, v := range s.getters {
					out[k] = v
				}
			}
		}
		return out
	}

	// 收集要替换的 CallExpr 节点 → 新文本
	type repl struct {
		node ast.Node
		text string
	}
	var repls []repl
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if text, ok := convertCall(fset, call, gettersAt(call)); ok {
			repls = append(repls, repl{call, text})
			// 不深入已迁移调用内部：替换按 offset 从后往前做，嵌套调用若同时
			// 收集会区间重叠。外层 Card 迁移后，其 children 内的嵌套调用在下一轮
			// （migrateFile 循环到收敛）再处理。
			return false
		}
		return true
	})
	if len(repls) == 0 {
		return 0, nil
	}

	out := string(src)
	// 从后往前替换，避免位置漂移。用 token offset。
	type posRepl struct {
		start, end int
		text       string
	}
	var prs []posRepl
	for _, r := range repls {
		prs = append(prs, posRepl{fset.Position(r.node.Pos()).Offset, fset.Position(r.node.End()).Offset, r.text})
	}
	// 按 start 降序
	for i := len(prs) - 1; i >= 0; i-- {
		p := prs[i]
		out = out[:p.start] + p.text + out[p.end:]
	}
	// 格式化
	fset2 := token.NewFileSet()
	f2, err := parser.ParseFile(fset2, path, out, parser.ParseComments)
	if err != nil {
		return 0, fmt.Errorf("migrated %s invalid Go: %w", path, err)
	}
	// 原文件未 import signal 但迁移生成了 Signal.*：补 import 再格式化。
	if needSignalImport {
		addSignalImport(f2)
	}
	var b strings.Builder
	if err := format.Node(&b, fset2, f2); err != nil {
		return 0, err
	}
	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		return 0, err
	}
	return len(repls), nil
}

// migrateFile 反复迁移直到收敛：外层组件（如 Card）迁移后，其 children 内
// 嵌套的组件调用（Progress/Input 等）会在下一轮暴露并被迁移。
func migrateFile(path string) error {
	total := 0
	for {
		n, err := migrateOnce(path)
		if err != nil {
			return err
		}
		total += n
		if n == 0 {
			break
		}
	}
	if total > 0 {
		fmt.Printf("  迁移 %s: %d 处\n", path, total)
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: propsmigrate <file.go> [file.go ...]")
		os.Exit(2)
	}
	for _, p := range os.Args[1:] {
		if err := migrateFile(p); err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}
	}
}
