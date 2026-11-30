#!/usr/bin/env bash
# 构建「浏览器内 Go 编译器」工具链：compile.wasm + link.wasm + 标准库/项目归档 blob。
#
# 原理：Go 编译器本身就是 Go 写的，可以 GOOS=wasip1 GOARCH=wasm 自举到 WASM。
# 在浏览器里配一个内存 WASI 文件系统（@bjorn3/browser_wasi_shim），喂入
# 预编译的 .a 归档 + importcfg，就能让浏览器真实编译 GX/Go 代码（非解释器）。
#
# 全链路已在 Go 1.27.2 实测：GX 编译产物（依赖 gxscene/signal）在内存 VFS 里
# 编译+链接成 js/wasm，导入接口与原生产物一致（gojs）。
#
# 产物（均走 .gitignore，不进 git）：
#   toolchain/compile.wasm   编译器（wasip1）
#   toolchain/link.wasm      链接器（wasip1）
#   toolchain/stdlib.bin     归档包：8字节小端 length + JSON index + .a 数据
set -euo pipefail
cd "$(dirname "$0")"

GOTOOLCHAIN="${GOTOOLCHAIN:-go1.27.2}"
GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
export GOTOOLCHAIN GOPROXY

TOOL_DIR="$(pwd)/toolchain"
BUILD_DIR="$(mktemp -d)"
trap 'rm -rf "$BUILD_DIR"' EXIT
mkdir -p "$TOOL_DIR"

echo "[1/5] 编译 Go 编译器与链接器为 WASM（wasip1）..."
( cd "$BUILD_DIR" && cat > go.mod <<EOF
module gxtoolchain

go 1.27.2
EOF
)
for tool in compile link; do
  ( cd "$BUILD_DIR" && GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags=-s -o "$TOOL_DIR/$tool.wasm" "cmd/$tool" )
  echo "  $tool.wasm: $(du -h "$TOOL_DIR/$tool.wasm" | cut -f1)"
done

echo "[2/5] 生成最小入口的 js/wasm 依赖归档清单..."
# 入口 import GX 产物 + 运行壳需要的全部包（gxscene/signal + gxapp/gxweb），
# 拉取完整依赖树（标准库 + gxcore + gxbackend-web）。运行壳用它把编译出的
# view() 挂到独立 DOM 容器渲染。
cat > "$BUILD_DIR/entry.go" <<'EOF'
package main
import (
  gxapp "github.com/robertpanvip/gox-core/runtime/app"
  gxscene "github.com/robertpanvip/gox-core/runtime/scene"
  Signal "github.com/robertpanvip/gox-core/runtime/signal"
  gxweb "github.com/robertpanvip/gox-backend-web"
  "syscall/js"
)
var _ = Signal.New[any]
var _ = gxscene.Render
var _ = gxapp.OpenWith
var _ = gxweb.NewBackendWithSelector
func main() { _ = js.Global() }
EOF
GXROOT="$(cd "$(dirname "$0")/../../../../gox-core" && pwd)"
WEBROOT="$(cd "$(dirname "$0")/../../../../gox-backend/web" && pwd)"
cat > "$BUILD_DIR/go.mod" <<EOF
module gxtoolchain

go 1.27.2
require (
  github.com/robertpanvip/gox-core v0.0.0
  github.com/robertpanvip/gox-backend-web v0.0.0
)
replace github.com/robertpanvip/gox-core => $GXROOT
replace github.com/robertpanvip/gox-backend-web => $WEBROOT
EOF
( cd "$BUILD_DIR" && GOWORK=off go mod tidy >/dev/null 2>&1 || true )

echo "[3/5] 收集 js/wasm 目标 .a 归档..."
GOWORK=off GOOS=js GOARCH=wasm go list -deps -export \
  -f '{{if .Export}}{{.ImportPath}}={{.Export}}{{end}}' \
  "$BUILD_DIR/entry.go" > "$BUILD_DIR/pkgs.txt" 2>/dev/null || \
  ( cd "$BUILD_DIR" && GOWORK=off GOOS=js GOARCH=wasm go list -deps -export \
      -f '{{if .Export}}{{.ImportPath}}={{.Export}}{{end}}' . > "$BUILD_DIR/pkgs.txt" )

echo "[4/5] 打包归档为 stdlib.bin（length + JSON index + .a 数据）..."
python3 - "$BUILD_DIR/pkgs.txt" "$TOOL_DIR/stdlib.bin" <<'PY'
import sys, json, os
pkgs_file, out_file = sys.argv[1], sys.argv[2]
pkgs = []
for line in open(pkgs_file, encoding="utf-8"):
    line = line.strip()
    if "=" not in line: continue
    ip, path = line.split("=", 1)
    if ip in ("command-line-arguments", "gxtoolchain") or not os.path.isfile(path): continue
    pkgs.append((ip, path))
parts = []
sizes = []
for ip, path in pkgs:
    with open(path, "rb") as f: data = f.read()
    parts.append(data)
    sizes.append(len(data))
# index 第二项写归档字节大小，供浏览器端切分（[importPath, byteSize]）。
index = [[ip, size] for (ip, _), size in zip(pkgs, sizes)]
idx = json.dumps(index).encode("utf-8")
blob = len(idx).to_bytes(8, "little") + idx
for p in parts: blob += p
with open(out_file, "wb") as f: f.write(blob)
print(f"  {len(pkgs)} 个归档, {len(blob)/1024/1024:.1f}MB")
PY

echo "[5/5] 完成。工具链产物："
ls -lh "$TOOL_DIR"/*.wasm "$TOOL_DIR"/*.bin
echo ""
echo "提示：这些产物不进 git（见 .gitignore）。发布到 GitHub release 后，"
echo "      前端构建脚本会下载并内联进单文件 playground.html。"
