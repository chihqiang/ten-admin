/**
 * 用户端 HTTP 客户端。
 *
 * 负责 API 前缀、令牌注入、统一 envelope 解包、401 刷新，
 * 以及敏感请求的 RSA/AES 信封加密。
 */
import { authStorage } from "@/lib/auth-storage";
import type { LoginResult } from "@/api/auth";

/** 后端统一响应结构。 */
interface Envelope<T> {
  code: number;
  msg: string;
  data: T;
}

/** 请求加密信封。 */
interface RequestEnvelope {
  kid: string;
  encKey: string;
  iv: string;
  data: string;
  ts: number;
  nonce: string;
}

/** 公钥接口返回。 */
interface PublicKeyInfo {
  kid: string;
  alg: string;
  publicKey: string;
}

/** 带 HTTP 状态码的 API 错误。 */
export class ApiError extends Error {
  status: number;
  requestCryptCode: string;

  constructor(message: string, status = 0, requestCryptCode = "") {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.requestCryptCode = requestCryptCode;
  }
}

/** 单次请求设置。 */
export interface ClientRequestSettings {
  /** 跳过 401 自动刷新，适合登录、注册等公开接口。 */
  skipAuthRefresh?: boolean;
}

/** 加密请求设置。 */
export interface SecureRequestSettings extends ClientRequestSettings {
  /** HTTP 方法，默认 POST。 */
  method?: string;
}

/** 刷新令牌结果：成功、会话确认失效、暂时性失败。 */
type RefreshResult = "ok" | "unauthorized" | "error";

/** 用户端 HTTP 客户端。 */
export class TenClient {
  readonly baseUrl =
    (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "/api/v1";

  private refreshing: Promise<RefreshResult> | null = null;
  private unauthorizedHandler: (() => void) | null = null;
  private publicKey: PublicKeyInfo | null = null;
  private loadingKey: Promise<PublicKeyInfo> | null = null;

  /** 注册会话失效回调：由应用入口清理 Pinia 并跳转登录。 */
  setUnauthorizedHandler(handler: () => void): void {
    this.unauthorizedHandler = handler;
  }

  /** 会话已确认失效：清理本地存储并通知应用层。 */
  private handleUnauthorized(): void {
    authStorage.clear();
    this.unauthorizedHandler?.();
  }

  /** 发送 GET 请求。 */
  get<T>(path: string, init: RequestInit = {}): Promise<T> {
    return this.request<T>(path, { ...init, method: "GET" });
  }

  /** 发送 JSON POST 请求。 */
  post<T>(path: string, payload?: unknown, init: RequestInit = {}): Promise<T> {
    return this.request<T>(path, {
      ...init,
      method: "POST",
      body: payload === undefined ? undefined : JSON.stringify(payload),
    });
  }

  /** 发送 JSON PUT 请求。 */
  put<T>(path: string, payload?: unknown, init: RequestInit = {}): Promise<T> {
    return this.request<T>(path, {
      ...init,
      method: "PUT",
      body: payload === undefined ? undefined : JSON.stringify(payload),
    });
  }

  /** 发送 JSON DELETE 请求。 */
  delete<T>(path: string, payload?: unknown, init: RequestInit = {}): Promise<T> {
    return this.request<T>(path, {
      ...init,
      method: "DELETE",
      body: payload === undefined ? undefined : JSON.stringify(payload),
    });
  }

  /** 发起普通 JSON 请求。 */
  async request<T>(
    path: string,
    init: RequestInit = {},
    settings: ClientRequestSettings = {},
    retry = true,
  ): Promise<T> {
    const headers = new Headers(init.headers);
    if (init.body && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
      headers.set("Content-Type", "application/json");
    }
    const token = authStorage.token();
    if (token) headers.set("Authorization", `Bearer ${token}`);

    const response = await fetch(`${this.baseUrl}${path}`, { ...init, headers });

    if (response.status === 401 && !settings.skipAuthRefresh) {
      const result = retry ? await this.refreshSession() : "unauthorized";
      if (result === "ok") {
        return this.request<T>(path, init, settings, false);
      }
      // 只有确认会话失效才登出；网络/5xx 失败保留登录态，让调用方重试。
      if (result === "unauthorized") this.handleUnauthorized();
    }

    let payload: Envelope<T> | null = null;
    try {
      payload = (await response.json()) as Envelope<T>;
    } catch {
      // 非 JSON 错误响应。
    }
    if (!response.ok || !payload || payload.code !== 0) {
      throw new ApiError(
        payload?.msg || `请求失败（${response.status}）`,
        response.status,
        response.headers.get("X-Request-Crypt-Code") ?? "",
      );
    }
    return payload.data;
  }

  /** 发送不按 envelope 解包的请求，适合第三方/原始 JSON 接口。 */
  async requestRaw<T>(
    path: string,
    init: RequestInit = {},
    settings: ClientRequestSettings = {},
    retry = true,
  ): Promise<T> {
    const headers = new Headers(init.headers);
    if (init.body && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
      headers.set("Content-Type", "application/json");
    }
    const token = authStorage.token();
    if (token) headers.set("Authorization", `Bearer ${token}`);

    const response = await fetch(`${this.baseUrl}${path}`, { ...init, headers });

    if (response.status === 401 && !settings.skipAuthRefresh) {
      const result = retry ? await this.refreshSession() : "unauthorized";
      if (result === "ok") {
        return this.requestRaw<T>(path, init, settings, false);
      }
      // 只有确认会话失效才登出；网络/5xx 失败保留登录态，让调用方重试。
      if (result === "unauthorized") this.handleUnauthorized();
    }

    let payload: unknown = null;
    try {
      payload = await response.json();
    } catch {
      // 非 JSON 响应。
    }
    if (!response.ok) {
      const message =
        payload && typeof payload === "object" && "msg" in payload
          ? String((payload as { msg?: unknown }).msg ?? "")
          : `请求失败（${response.status}）`;
      throw new ApiError(
        message || `请求失败（${response.status}）`,
        response.status,
        response.headers.get("X-Request-Crypt-Code") ?? "",
      );
    }
    return payload as T;
  }

  /** 加密请求：先获取公钥并构造信封，再复用统一请求流程。 */
  async secureRequest<T>(
    path: string,
    payload: unknown,
    settings: SecureRequestSettings = {},
    retryKey = true,
  ): Promise<T> {
    const body = await this.encryptRequest(payload);
    try {
      return await this.request<T>(
        path,
        { method: settings.method ?? "POST", body },
        { skipAuthRefresh: settings.skipAuthRefresh },
      );
    } catch (error) {
      // 密钥轮换后，旧 kid 或旧公钥会导致解密失败，刷新公钥后重试一次。
      const retryable = error instanceof ApiError &&
        (error.requestCryptCode === "ENVELOPE_UNKNOWN_KID" ||
          error.requestCryptCode === "ENVELOPE_DECRYPT_FAILED");
      if (retryKey && retryable) {
        this.clearRequestCryptKey();
        return this.secureRequest<T>(path, payload, settings, false);
      }
      throw error;
    }
  }

  /** 清除公钥缓存，密钥轮换后调用。 */
  clearRequestCryptKey() {
    this.publicKey = null;
  }

  /** 使用刷新令牌续期。区分“会话失效”和“暂时性失败”，避免网络抖动误登出。 */
  private async refreshSession(): Promise<RefreshResult> {
    const refreshToken = authStorage.refreshToken();
    if (!refreshToken) return "unauthorized";
    if (!this.refreshing) {
      this.refreshing = (async (): Promise<RefreshResult> => {
        const body = await this.encryptRequest({ refreshToken });
        const response = await fetch(`${this.baseUrl}/user/auth/refresh`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body,
        });
        // 400/401 表示刷新令牌本身无效；其余非 2xx 视为暂时性故障。
        if (response.status === 400 || response.status === 401) return "unauthorized";
        if (!response.ok) return "error";
        const payload = (await response.json()) as Envelope<LoginResult>;
        authStorage.save(payload.data.token, payload.data.refreshToken, payload.data.user);
        return "ok";
      })().catch((): RefreshResult => "error").finally(() => { this.refreshing = null; });
    }
    return this.refreshing;
  }

  /** 获取当前请求加密公钥。 */
  private async getPublicKey(): Promise<PublicKeyInfo> {
    if (this.publicKey) return this.publicKey;
    if (!this.loadingKey) {
      this.loadingKey = fetch(`${this.baseUrl}/security/keys`, { headers: { Accept: "application/json" } })
        .then(async (response) => {
          if (!response.ok) throw new Error("无法获取请求加密公钥");
          const payload = (await response.json()) as { data?: PublicKeyInfo[] };
          const key = payload.data?.[0];
          if (!key?.publicKey) throw new Error("请求加密公钥为空");
          this.publicKey = key;
          return key;
        })
        .finally(() => { this.loadingKey = null; });
    }
    return this.loadingKey;
  }

  /** 生成请求加密信封。 */
  private async encryptRequest(payload: unknown): Promise<string> {
    const key = await this.getPublicKey();
    const publicKey = await crypto.subtle.importKey(
      "spki",
      this.pemToBuffer(key.publicKey),
      { name: "RSA-OAEP", hash: "SHA-256" },
      false,
      ["encrypt"],
    );
    const aesKey = crypto.getRandomValues(new Uint8Array(32));
    const iv = crypto.getRandomValues(new Uint8Array(12));
    const symmetricKey = await crypto.subtle.importKey(
      "raw", aesKey, { name: "AES-GCM" }, false, ["encrypt"],
    );
    const ts = Math.floor(Date.now() / 1000);
    const nonce = Array.from(
      crypto.getRandomValues(new Uint8Array(16)),
      (value) => value.toString(16).padStart(2, "0"),
    ).join("");
    // kid/ts/nonce 是密文之外的字段，必须作为 AAD 参与认证，与服务端
    // Envelope.AAD() 的格式保持一致，否则它们可被改写后重放。
    const additionalData = new TextEncoder().encode(`${key.kid}|${ts}|${nonce}`);
    const plain = new TextEncoder().encode(JSON.stringify(payload));
    const data = await crypto.subtle.encrypt(
      { name: "AES-GCM", iv, additionalData },
      symmetricKey,
      plain,
    );
    const encKey = await crypto.subtle.encrypt({ name: "RSA-OAEP" }, publicKey, aesKey);
    const envelope: RequestEnvelope = {
      kid: key.kid,
      encKey: this.toBase64(encKey),
      iv: this.toBase64(iv),
      data: this.toBase64(data),
      ts,
      nonce,
    };
    return JSON.stringify(envelope);
  }

  /** ArrayBuffer / Uint8Array 转 base64。 */
  private toBase64(buffer: ArrayBuffer | Uint8Array): string {
    const bytes = buffer instanceof Uint8Array ? buffer : new Uint8Array(buffer);
    let binary = "";
    for (const byte of bytes) binary += String.fromCharCode(byte);
    return btoa(binary);
  }

  /** PEM 公钥转 ArrayBuffer。 */
  private pemToBuffer(pem: string): ArrayBuffer {
    const raw = pem.replace(/-----BEGIN PUBLIC KEY-----|-----END PUBLIC KEY-----|\s/g, "");
    const binary = atob(raw);
    const bytes = new Uint8Array(binary.length);
    for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index);
    return bytes.buffer;
  }
}

/** 全局 HTTP 客户端。 */
export const client = new TenClient();
