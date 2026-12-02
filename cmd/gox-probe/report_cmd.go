package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

// cmdReport 是阶段 5 的统一报告命令：
//
//	gox-probe report export -in result1.json -in result2.json \
//	    -case app=dashboard/gpu -case conformance=rust/gpui \
//	    -title "跨仓库报告" -out report/
//
// 每个 -in 对应一个 -case（case 名含后端维度），状态从结果 JSON 的 status 字段读取。
// 输出 report/summary.json + summary.html + cases/<case>.json。
func cmdReport(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: gox-probe report export -in FILE -case NAME [-out DIR]")
	}
	switch args[0] {
	case "export":
		return reportExport(args[1:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "用法: gox-probe report export -in FILE -case NAME [-title T] [-out DIR]")
		return nil
	default:
		return fmt.Errorf("未知 report 子命令 %q（可用 export）", args[0])
	}
}

// stringListFlag 支持重复 -in / -case。
type stringListFlag []string

func (s *stringListFlag) String() string { return strings.Join(*s, ",") }
func (s *stringListFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func reportExport(args []string) error {
	fs := flag.NewFlagSet("report export", flag.ContinueOnError)
	var inputs, cases stringListFlag
	fs.Var(&inputs, "in", "结果 JSON 路径（可重复）")
	fs.Var(&cases, "case", "用例名，与 -in 一一对应（可重复，如 dashboard/gpu）")
	title := fs.String("title", "gox 跨仓库测试报告", "报告标题")
	out := fs.String("out", "report", "报告输出目录")
	fs.Parse(args)

	if len(inputs) == 0 {
		return fmt.Errorf("report export 需要至少一个 -in")
	}
	if len(cases) != len(inputs) {
		return fmt.Errorf("-case 数量(%d) 必须与 -in 数量(%d) 一致", len(cases), len(inputs))
	}
	rep := &probe.Report{Title: *title, Generated: time.Now().UTC().Format(time.RFC3339)}
	for i, in := range inputs {
		raw, err := os.ReadFile(in)
		if err != nil {
			return fmt.Errorf("读取结果 %s: %w", in, err)
		}
		if !json.Valid(raw) {
			return fmt.Errorf("结果 %s 不是合法 JSON", in)
		}
		// kind 从 case 名的前缀推断（app= / conformance= / module= / stress= ...）。
		kind := ""
		caseName := cases[i]
		if idx := strings.Index(caseName, "="); idx > 0 {
			kind = caseName[:idx]
			caseName = caseName[idx+1:]
		}
		rep.AddResult(caseName, kind, "", json.RawMessage(raw))
	}
	summaryPath, err := rep.Export(*out)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "报告已导出: %s（总体 %s）\n", summaryPath, rep.Summary.Overall)
	return writeJSON("", map[string]any{
		"summary_path": summaryPath,
		"html_path":    filepath.Join(*out, "summary.html"),
		"overall":      string(rep.Summary.Overall),
		"summary":      rep.Summary,
	})
}
