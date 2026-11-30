// 单文件内联资源的 zstd 解压：纯 JS 解码器 fzstd（~8KB），无需浏览器
// DecompressionStream（它不支持 br，且 gzip 体积更大）。Python 端 pack.py
// 用 zstd level 19 压缩，实测 fzstd 解压字节完全一致、20MB 约 180ms。

import { decompress } from "fzstd";

/** 把 base64 编码的 zstd 数据解成字节（atob 逐字节，避免大数组 spread 爆栈）。 */
export function decodeZstdBase64(b64: string): Uint8Array<ArrayBuffer> {
  const binary: string = atob(b64);
  const packed: Uint8Array<ArrayBuffer> = new Uint8Array(binary.length);
  for (let i: number = 0; i < binary.length; i++) {
    packed[i] = binary.charCodeAt(i);
  }
  return decompress(packed) as Uint8Array<ArrayBuffer>;
}
