// 浏览器内 Go 编译器 Worker。
//
// 用 WASM 版的 Go 编译器（compile.wasm + link.wasm，由 cmd/compile + cmd/link
// 以 GOOS=wasip1 GOARCH=wasm 自举编译）配合内存 WASI 文件系统，在浏览器里
// 真实编译 GX/Go 源码成 js/wasm。这不是解释器——完整 Go 语法、真实类型检查。
//
// 消息协议（与主线程 compiler-client.ts 约定）：
//   主线程 → Worker  { type: "init", compileWasm, linkWasm, stdlib }
//   主线程 → Worker  { type: "compile", id, source }
//   Worker → 主线程  { type: "ready" }
//   Worker → 主线程  { type: "result", id, wasm?, error?, logs? }

import { WASI, File, OpenFile, ConsoleStdout, PreopenDirectory } from "@bjorn3/browser_wasi_shim";

const enc = new TextEncoder();
const dec = new TextDecoder();

interface Archive { readonly ip: string; readonly bytes: Uint8Array<ArrayBuffer> }

let compileWasm: Uint8Array<ArrayBuffer> | null = null;
let linkWasm: Uint8Array<ArrayBuffer> | null = null;
let archives: readonly Archive[] = [];

type InMessage =
  | { readonly type: "init"; readonly compileWasm: Uint8Array<ArrayBuffer>; readonly linkWasm: Uint8Array<ArrayBuffer>; readonly stdlib: Uint8Array<ArrayBuffer> }
  | { readonly type: "compile"; readonly id: number; readonly source: string };

type OutMessage =
  | { readonly type: "ready" }
  | { readonly type: "result"; readonly id: number; readonly wasm?: Uint8Array<ArrayBuffer>; readonly error?: string; readonly logs?: string };

function post(msg: OutMessage): void {
  self.postMessage(msg);
}

/** 解析 stdlib.bin：8 字节小端 length + JSON index([ip,byteSize]) + 顺序归档数据。 */
function parseStdlib(blob: Uint8Array<ArrayBuffer>): readonly Archive[] {
  const view = new DataView(blob.buffer, blob.byteOffset, blob.byteLength);
  const idxLen = Number(view.getBigUint64(0, true));
  const index: ReadonlyArray<readonly [string, number]> = JSON.parse(
    dec.decode(blob.subarray(8, 8 + idxLen)),
  ) as ReadonlyArray<readonly [string, number]>;
  let off = 8 + idxLen;
  const out: Archive[] = [];
  for (let i = 0; i < index.length; i++) {
    const ip = index[i]?.[0] ?? "";
    const size = index[i]?.[1] ?? 0;
    const bytes: Uint8Array<ArrayBuffer> = blob.slice(off, off + size);
    out.push({ ip, bytes });
    off += size;
  }
  return out;
}

/** 构造 importcfg：每个 import path 映射到平铺归档文件名 aN.a。 */
function buildImportcfg(): string {
  return archives.map((a, i) => `packagefile ${a.ip}=a${i}.a`).join("\n") + "\n";
}

interface WasiRun { readonly stdout: string; readonly stderr: string; readonly writes: Map<string, Uint8Array<ArrayBuffer>> }

/** 运行一次 WASI 编译器程序。shim 的类型声明不完整，用局部 any 断言绕过。 */
async function runWasi(
  wasmBytes: Uint8Array<ArrayBuffer>,
  args: readonly string[],
  files: ReadonlyMap<string, Uint8Array<ArrayBuffer>>,
): Promise<WasiRun> {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const S: any = { WASI, File, OpenFile, ConsoleStdout, PreopenDirectory };
  const entries: Array<[string, InstanceType<typeof File>]> = [];
  for (const [name, data] of files) entries.push([name, new S.File(data)]);
  let stdout = "";
  let stderr = "";
  const rootFd = new S.PreopenDirectory("/", entries);
  const fds = [
    new S.OpenFile(new S.File(new Uint8Array(0))),
    S.ConsoleStdout.lineBuffered((m: string): void => { stdout += m + "\n"; }),
    S.ConsoleStdout.lineBuffered((m: string): void => { stderr += m + "\n"; }),
    rootFd,
  ];
  // 显式 GOOS=js GOARCH=wasm：编译器自身跑在 wasip1，但交叉编译出 js/wasm。
  const wasi = new S.WASI([...args], ["PWD=/", "GOOS=js", "GOARCH=wasm"], fds);
  const mod = await WebAssembly.compile(wasmBytes);
  const inst = await WebAssembly.instantiate(mod, { wasi_snapshot_preview1: wasi.wasiImport });
  try {
    wasi.start(inst);
  } catch (e) {
    if (!(e instanceof Error && e.constructor.name === "WASIProcExit")) {
      const msg = e instanceof Error ? e.message : String(e);
      stderr += "\n[wasi] " + msg;
    }
  }
  const writes = new Map<string, Uint8Array<ArrayBuffer>>();
  for (const [name, inode] of rootFd.dir.contents) {
    if (inode instanceof S.File) {
      writes.set(name, new Uint8Array(inode.data));
    }
  }
  return { stdout, stderr, writes };
}

/** 编译一段完整 Go 源码成 js/wasm。 */
async function compile(id: number, source: string): Promise<void> {
  if (compileWasm === null || linkWasm === null) {
    post({ type: "result", id, error: "编译器未初始化" });
    return;
  }
  try {
    const importcfg = buildImportcfg();
    const files = new Map<string, Uint8Array<ArrayBuffer>>();
    archives.forEach((a, i) => files.set(`a${i}.a`, a.bytes));
    files.set("importcfg", enc.encode(importcfg));
    files.set("gxview.go", enc.encode(source));

    const cr = await runWasi(compileWasm, [
      "compile", "-o", "main.a", "-p", "main", "-lang=go1.27", "-complete",
      "-trimpath=/", "-importcfg", "importcfg", "-pack", "gxview.go",
    ], files);
    if (cr.stderr.trim()) {
      post({ type: "result", id, error: cr.stderr.trim(), logs: cr.stdout });
      return;
    }
    const mainA = cr.writes.get("main.a");
    if (mainA === undefined) {
      post({ type: "result", id, error: "编译未产出 main.a", logs: cr.stdout });
      return;
    }

    const files2 = new Map(files);
    files2.set("main.a", mainA);
    const lr = await runWasi(linkWasm, [
      "link", "-s", "-w", "-o", "main.wasm", "-importcfg", "importcfg",
      "-buildmode=exe", "main.a",
    ], files2);
    if (lr.stderr.trim()) {
      post({ type: "result", id, error: lr.stderr.trim(), logs: lr.stdout });
      return;
    }
    const wasm = lr.writes.get("main.wasm");
    if (wasm === undefined) {
      post({ type: "result", id, error: "链接未产出 main.wasm", logs: lr.stdout });
      return;
    }
    post({ type: "result", id, wasm, logs: cr.stdout + lr.stdout });
  } catch (e) {
    const msg = e instanceof Error ? (e.stack ?? e.message) : String(e);
    post({ type: "result", id, error: msg });
  }
}

self.onmessage = (ev: MessageEvent<InMessage>): void => {
  const msg = ev.data;
  if (msg.type === "init") {
    compileWasm = msg.compileWasm;
    linkWasm = msg.linkWasm;
    archives = parseStdlib(msg.stdlib);
    post({ type: "ready" });
    return;
  }
  if (msg.type === "compile") {
    void compile(msg.id, msg.source);
  }
};
