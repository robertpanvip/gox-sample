#!/usr/bin/env python3
"""把 wasm_exec.js + 严格 TS 编译产物 + app.wasm 内联进 index.html，
产出可用 file:// 双击打开的单文件 playground.html。

浏览器在 file:// 下禁止 fetch 本地文件，因此 wasm 以 base64 注入全局变量，
由 src/main.ts 离线实例化（服务器部署仍走 fetch 回退）。wasm 先 gzip 压缩
再 base64：单文件从 ~6.8MB 降到 ~1.9MB，加载更快；前端用原生
DecompressionStream('gzip') 解压。
"""
import base64
import gzip
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent


def js_block(text: str, label: str) -> str:
    """Prepare JS source for inlining; avoid closing the HTML script tag early."""
    text = text.replace("</script>", "<\\/script>")
    return f"/* ==== {label} ==== */\n{text}"


def main() -> None:
    html = (ROOT / "index.html").read_text(encoding="utf-8")

    wasm_exec = js_block((ROOT / "wasm_exec.js").read_text(encoding="utf-8"),
                         "wasm_exec.js (Go runtime)")
    # 前端由 esbuild 打包成 IIFE（dist/main-bundle.js），无 import/export，
    # 可直接内联进普通 <script>。tsc 产物 dist/main.js 仅用于类型检查留存。
    bundle = ROOT / "dist" / "main-bundle.js"
    if not bundle.is_file():
        bundle = ROOT / "dist" / "main.js"
    main_js = bundle.read_text(encoding="utf-8")
    main_js = re.sub(r"//[#@] sourceMappingURL=.*", "", main_js)
    main_js = js_block(main_js, "frontend bundle (strict TS 7, IIFE)")

    # 先 gzip 再 base64：wasm 从 ~5MB 压到 ~1.4MB，单文件体积大幅下降，
    # 浏览器加载/传输更快；前端用原生 DecompressionStream('gzip') 还原。
    wasm_gz = gzip.compress((ROOT / "app.wasm").read_bytes(), compresslevel=9)
    wasm_b64 = base64.b64encode(wasm_gz).decode("ascii")
    inject = ('<script>window.__GX_PLAYGROUND_WASM_B64__="' + wasm_b64 + '";</script>')

    # 浏览器内 Go 编译器工具链（可选）：由 build-toolchain.sh 生成。
    # 存在则 gzip+base64 内联，让单文件支持「真实编译」；不存在则前端显示不可用。
    tool_dir = ROOT / "toolchain"
    worker_js = ROOT / "dist-worker" / "compiler-worker.js"
    toolchain_files = [
        tool_dir / "compile.wasm",
        tool_dir / "link.wasm",
        tool_dir / "stdlib.bin",
        worker_js,
    ]
    if all(p.is_file() for p in toolchain_files):
        def b64gz(path: Path) -> str:
            return base64.b64encode(gzip.compress(path.read_bytes(), compresslevel=9)).decode("ascii")
        # worker.js 是文本，直接 base64（前端 TextDecoder 解）；其余 gzip+base64。
        worker_b64 = base64.b64encode(worker_js.read_bytes()).decode("ascii")
        tool_obj = (
            '{'
            f'"compileWasm":"{b64gz(toolchain_files[0])}",'
            f'"linkWasm":"{b64gz(toolchain_files[1])}",'
            f'"stdlib":"{b64gz(toolchain_files[2])}",'
            f'"workerJs":"{worker_b64}"'
            '}'
        )
        inject += '\n  <script>window.__GX_COMPILER_B64__=' + tool_obj + ';</script>'
        print("  toolchain inlined (compile+link+stdlib+worker)")
    else:
        print("  toolchain not built; skipping in-browser compiler (run build-toolchain.sh)")

    html = html.replace("<script src=\"wasm_exec.js\"></script>",
                        "<script>\n" + wasm_exec + "\n</script>")
    html = html.replace("<script type=\"module\" src=\"dist/main.js\"></script>",
                        inject + "\n  <script>\n" + main_js + "\n</script>")

    out = ROOT / "playground.html"
    out.write_text(html, encoding="utf-8")
    print(f"generated {out} ({out.stat().st_size / 1024 / 1024:.2f} MB)")


if __name__ == "__main__":
    main()
