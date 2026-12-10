/**
 * 复制文本到剪贴板，返回是否成功。
 *
 * 优先使用 Clipboard API；在非安全上下文或浏览器拒绝授权时，回退到
 * 临时 textarea + execCommand，保证本地 HTTP 调试时也能复制。
 */
export async function copyText(text: string): Promise<boolean> {
  if (typeof navigator !== "undefined" && navigator.clipboard) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // 继续尝试兼容方案。
    }
  }

  if (typeof document === "undefined") return false;
  try {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    const copied = document.execCommand("copy");
    document.body.removeChild(textarea);
    return copied;
  } catch {
    return false;
  }
}

/** 把相对地址解析为当前站点的绝对地址后复制。 */
export async function copyURL(url: string): Promise<boolean> {
  if (typeof window === "undefined") return false;
  return copyText(new URL(url, window.location.origin).toString());
}
