/**
 * 把外部传入的跳转地址收敛为同源站内路径。
 *
 * 只接受以单个 "/" 开头的站内地址：`//evil.com`、`https://evil.com`、
 * 反斜杠变体等一律回退到 fallback，避免开放重定向。
 */
export function safeInternalPath(value: unknown, fallback = "/user"): string {
  if (typeof value !== "string") return fallback;
  const raw = value.trim();
  if (!raw.startsWith("/") || raw.startsWith("//") || raw.includes("\\")) {
    return fallback;
  }
  if (typeof window === "undefined") return fallback;
  try {
    const url = new URL(raw, window.location.origin);
    if (url.origin !== window.location.origin) return fallback;
    return `${url.pathname}${url.search}${url.hash}`;
  } catch {
    return fallback;
  }
}
