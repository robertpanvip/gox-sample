// 浏览器内 Go 编译器客户端：管理 Worker、注入工具链、把 GX 源码编译成 wasm
// 并用独立 Go 运行时实例加载，渲染到 #preview-target 容器。
//
// 严格 TS 7：全程零 any，所有跨 Worker 消息都有显式类型。

interface CompileResult {
  readonly ok: boolean;
  readonly wasm?: Uint8Array<ArrayBuffer>;
  readonly error?: string;
  readonly logs?: string;
}

type WorkerOut =
  | { readonly type: "ready" }
  | { readonly type: "result"; readonly id: number; readonly wasm?: Uint8Array<ArrayBuffer>; readonly error?: string; readonly logs?: string };

type WorkerIn =
  | { readonly type: "init"; readonly compileWasm: Uint8Array<ArrayBuffer>; readonly linkWasm: Uint8Array<ArrayBuffer>; readonly stdlib: Uint8Array<ArrayBuffer> }
  | { readonly type: "compile"; readonly id: number; readonly source: string };

interface ToolchainB64 {
  readonly compileWasm: string;
  readonly linkWasm: string;
  readonly stdlib: string;
  /** compiler-worker.js 源码（esbuild 单文件 bundle），构造 blob Worker。 */
  readonly workerJs: string;
}

/** 从 base64 解出字节（atob 后逐字节，避免大数组 spread 爆栈）。 */
function decodeBase64(b64: string): Uint8Array<ArrayBuffer> {
  const binary: string = atob(b64);
  const buf: ArrayBuffer = new ArrayBuffer(binary.length);
  const bytes: Uint8Array<ArrayBuffer> = new Uint8Array(buf);
  for (let i: number = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

async function gunzip(bytes: Uint8Array<ArrayBuffer>): Promise<Uint8Array<ArrayBuffer>> {
  if (typeof DecompressionStream === "undefined") {
    throw new Error("浏览器不支持 DecompressionStream，无法解压编译器工具链");
  }
  const stream: ReadableStream<Uint8Array<ArrayBuffer>> = new Blob([bytes]).stream()
    .pipeThrough(new DecompressionStream("gzip")) as ReadableStream<Uint8Array<ArrayBuffer>>;
  const buf: ArrayBuffer = await new Response(stream).arrayBuffer();
  return new Uint8Array(buf);
}

/** 编译器客户端：单例，懒初始化 Worker。 */
export class CompilerClient {
  private worker: Worker | null = null;
  private readyPromise: Promise<void> | null = null;
  private nextId: number = 1;
  private readonly pending: Map<number, (r: CompileResult) => void> = new Map();

  constructor() {}

  /** 懒初始化：创建 Worker → 解压工具链 → 注入 → 等 ready。 */
  private init(): Promise<void> {
    if (this.readyPromise !== null) return this.readyPromise;
    this.readyPromise = (async (): Promise<void> => {
      const b64map: ToolchainB64 | undefined = window.__GX_COMPILER_B64__ as ToolchainB64 | undefined;
      if (b64map === undefined) {
        throw new Error("缺少编译器工具链（__GX_COMPILER_B64__）");
      }
      const compileP = gunzip(decodeBase64(b64map.compileWasm));
      const linkP = gunzip(decodeBase64(b64map.linkWasm));
      const stdlibP = gunzip(decodeBase64(b64map.stdlib));
      const compileGz: Uint8Array<ArrayBuffer> = await compileP;
      const linkGz: Uint8Array<ArrayBuffer> = await linkP;
      const stdlibGz: Uint8Array<ArrayBuffer> = await stdlibP;
      // Worker 源码由打包脚本内联，构造 blob URL（file:// 下无法 fetch 独立 js）。
      const workerSrc: string = new TextDecoder().decode(decodeBase64(b64map.workerJs));
      const blobUrl: string = URL.createObjectURL(new Blob([workerSrc], { type: "text/javascript" }));
      const wk: Worker = new Worker(blobUrl);
      this.worker = wk;

      await new Promise<void>((resolve: () => void): void => {
        let resolved = false;
        const handler = (ev: MessageEvent<WorkerOut>): void => {
          if (ev.data.type === "ready") {
            // 不能移除 handler：它还要持续处理后续 compile 的 result 消息。
            if (!resolved) { resolved = true; resolve(); }
          } else if (ev.data.type === "result") {
            const msg = ev.data;
            const done = this.pending.get(msg.id);
            if (done !== undefined) {
              this.pending.delete(msg.id);
              const base = { ok: msg.wasm !== undefined };
              const result: CompileResult = msg.wasm !== undefined
                ? { ...base, wasm: msg.wasm }
                : { ...base, ...(msg.error !== undefined ? { error: msg.error } : {}), ...(msg.logs !== undefined ? { logs: msg.logs } : {}) };
              done(result);
            }
          }
        };
        wk.addEventListener("message", handler);
        // 必须在注册 handler 后立即发送 init——否则等 ready 的 promise 死锁。
        const initMsg: WorkerIn = { type: "init", compileWasm: compileGz, linkWasm: linkGz, stdlib: stdlibGz };
        wk.postMessage(initMsg);
      });
    })();
    return this.readyPromise;
  }

  /** 把 GX 源码编译成 wasm 字节。 */
  async compile(source: string): Promise<CompileResult> {
    await this.init();
    const wk: Worker | null = this.worker;
    if (wk === null) return { ok: false, error: "Worker 未就绪" };
    const id: number = this.nextId++;
    return await new Promise<CompileResult>((resolve: (r: CompileResult) => void): void => {
      this.pending.set(id, resolve);
      const msg: WorkerIn = { type: "compile", id, source };
      wk.postMessage(msg);
    });
  }

  /** 把编译出的 wasm 用独立 Go 运行时加载到预览容器。 */
  async runPreview(wasmBytes: Uint8Array<ArrayBuffer>): Promise<void> {
    const go: InstanceType<Window["Go"]> = new window.Go();
    const mod: WebAssembly.Module = await WebAssembly.compile(wasmBytes);
    const inst: WebAssembly.Instance = await WebAssembly.instantiate(mod, go.importObject);
    void go.run(inst);
  }
}
