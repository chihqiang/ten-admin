/**
 * 统一 HTTP 客户端与 API 通用类型。
 *
 * 业务 API 统一通过文件末尾的 client 单例发起请求，不直接使用 ky。
 */
import ky, { HTTPError } from "ky";

import { env } from "@/lib/env";
import { clearQueryCache } from "@/lib/query-client";
import { useAuthStore } from "@/lib/stores";

/** 后端统一响应结构，业务数据在 data 字段中。 */
export interface ApiEnvelope<T> {
  code: number;
  msg: string;
  data: T;
  request_id?: string;
}

/** 后端错误响应体。 */
export interface ApiErrorPayload {
  code?: number;
  msg?: string;
}

/** 分页接口的统一返回结构。 */
export interface PageResult<T> {
  list: T[];
  page: number;
  size: number;
  total: number;
}

/** 带 HTTP 状态码和后端业务码的请求错误。 */
export class ApiError extends Error {
  readonly status?: number;
  readonly code?: number;
  readonly requestCryptCode?: string;

  constructor(message: string, status?: number, code?: number, requestCryptCode?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.requestCryptCode = requestCryptCode;
  }
}

/** 请求加密公钥。 */
interface PublicKeyInfo {
  kid: string;
  alg: string;
  publicKey: string;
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

/** 单次请求的行为配置。 */
export interface ApiRequestSettings {
  skipAuthRefresh?: boolean;
}

/** 加密请求配置。 */
export interface SecureRequestSettings extends ApiRequestSettings {
  /** 加密请求使用的 HTTP 方法，默认 POST。 */
  method?: "post" | "put" | "delete";
}

/** ky.create 返回的实例类型。 */
type KyInstance = ReturnType<typeof ky.create>;
/** ky 请求参数类型。 */
type HttpOptions = Parameters<KyInstance>[1];

/**
 * 业务 HTTP 客户端。
 *
 * - 自动注入 Bearer token；
 * - 解包后端 { code, msg, data } 响应；
 * - 把网络错误、HTTP 错误统一转换为 ApiError；
 * - 401 时调用 refreshHandler 刷新令牌，并重试一次原请求。
 */
export class TenClient {
  /** 带认证头的 ky 实例。 */
  private readonly client: KyInstance;
  /** 不带认证头的 ky 实例，用于登录、刷新等公开请求。 */
  private readonly plainClient: KyInstance;
  /** 注册的刷新令牌函数，由 auth 模块注入。 */
  private refreshHandler: (() => Promise<unknown>) | null = null;
  /** 请求加密公钥缓存。 */
  private publicKey: PublicKeyInfo | null = null;
  /** 公钥加载中的并发请求。 */
  private loadingKey: Promise<PublicKeyInfo> | null = null;

  constructor() {
    this.client = ky.create({
      prefix: env.apiBaseUrl,
      timeout: 15_000,
      retry: 0,
      hooks: {
        beforeRequest: [
          ({ request }) => {
            const token = useAuthStore.getState().token;
            if (token) {
              request.headers.set("Authorization", `Bearer ${token}`);
            }
          },
        ],
      },
    });
    this.plainClient = ky.create({
      prefix: env.apiBaseUrl,
      timeout: 15_000,
      retry: 0,
    });
  }

  /** 注册刷新令牌函数。 */
  setRefreshHandler(handler: () => Promise<unknown>): void {
    this.refreshHandler = handler;
  }

  /** 发送 GET 请求。 */
  get<T>(path: string, settings: ApiRequestSettings = {}): Promise<T> {
    return this.request<T>(path, { method: "get" }, settings);
  }

  /** 发送 POST 请求；FormData 走 body，其余走 JSON。 */
  post<T>(path: string, body?: unknown, settings: ApiRequestSettings = {}): Promise<T> {
    if (body instanceof FormData) {
      return this.request<T>(path, { method: "post", body }, settings);
    }
    return this.request<T>(path, { method: "post", json: body }, settings);
  }

  /** 发送 PUT 请求。 */
  put<T>(path: string, json?: unknown, settings: ApiRequestSettings = {}): Promise<T> {
    return this.request<T>(path, { method: "put", json }, settings);
  }

  /** 发送 DELETE 请求；部分接口需要在 body 中携带确认信息。 */
  delete<T>(path: string, body?: unknown): Promise<T> {
    if (body === undefined) {
      return this.request<T>(path, { method: "delete" });
    }
    return this.request<T>(path, { method: "delete", json: body });
  }

  /**
   * 发送底层请求，并处理响应解包和 401 刷新。
   *
   * skipAuthRefresh 为 true 时不会触发刷新，适合登录、刷新令牌等公开接口。
   */
  async request<T>(
    path: string,
    options: HttpOptions = {},
    settings: ApiRequestSettings = {},
    retried = false
  ): Promise<T> {
    try {
      return await this.execute<T>(this.client, path, options);
    } catch (error) {
      const apiError = error instanceof ApiError ? error : await this.normalizeError(error);

      if (!retried && !settings.skipAuthRefresh && apiError.status === 401) {
        if (!this.refreshHandler) {
          this.resetAuthSession();
          throw new ApiError("登录已过期，请重新登录", 401);
        }
        try {
          await this.refreshHandler();
        } catch (refreshError) {
          const refreshApiError =
            refreshError instanceof ApiError
              ? refreshError
              : await this.normalizeError(refreshError);
          // 只有明确 401 才说明刷新令牌失效；429/5xx/网络错误应保留会话，
          // 让用户重试，而不是把合法登录态直接清掉。
          if (refreshApiError.status === 401) {
            this.resetAuthSession();
            throw new ApiError("登录已过期，请重新登录", 401);
          }
          throw refreshApiError;
        }
        return this.request<T>(path, options, settings, true);
      }

      if (apiError.status === 401 && !settings.skipAuthRefresh) {
        this.resetAuthSession();
      }
      throw apiError;
    }
  }

  /** 使用无认证客户端发送请求，适合 refresh 等公开接口。 */
  async raw<T>(path: string, options: HttpOptions = {}): Promise<T> {
    return this.execute<T>(this.plainClient, path, options);
  }

  /** 发送加密 POST 请求。 */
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
        { method: settings.method ?? "post", json: body },
        settings,
      );
    } catch (error) {
      const apiError = error instanceof ApiError ? error : await this.normalizeError(error);
      const retryable =
        apiError.requestCryptCode === "ENVELOPE_UNKNOWN_KID" ||
        apiError.requestCryptCode === "ENVELOPE_DECRYPT_FAILED";
      if (retryKey && retryable) {
        this.clearRequestCryptKey();
        return this.secureRequest<T>(path, payload, settings, false);
      }
      throw apiError;
    }
  }

  /** 清除请求加密公钥缓存，密钥轮换后调用。 */
  clearRequestCryptKey(): void {
    this.publicKey = null;
  }

  /** 获取当前请求加密公钥。 */
  private async getPublicKey(): Promise<PublicKeyInfo> {
    if (this.publicKey) return this.publicKey;
    if (!this.loadingKey) {
      this.loadingKey = this.raw<PublicKeyInfo[]>("security/keys")
        .then((keys) => {
          const key = keys[0];
          if (!key?.publicKey) throw new ApiError("请求加密公钥为空");
          this.publicKey = key;
          return key;
        })
        .finally(() => { this.loadingKey = null; });
    }
    return this.loadingKey;
  }

  /** 构造请求加密信封。 */
  private async encryptRequest(payload: unknown): Promise<RequestEnvelope> {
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
    return {
      kid: key.kid,
      encKey: this.toBase64(encKey),
      iv: this.toBase64(iv),
      data: this.toBase64(data),
      ts,
      nonce,
    };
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

  /** 执行 ky 请求，并把 ApiEnvelope 解包为业务数据。 */
  private async execute<T>(
    httpClient: KyInstance,
    path: string,
    options: HttpOptions
  ): Promise<T> {
    try {
      const payload = await httpClient(path, options).json<ApiEnvelope<T> | T>();
      if (this.isApiEnvelope<T>(payload)) {
        if (payload.code !== 0) {
          throw new ApiError(payload.msg || "请求失败", 200, payload.code);
        }
        return payload.data;
      }
      return payload as T;
    } catch (error) {
      throw await this.normalizeError(error);
    }
  }

  /** 清理会话相关的客户端状态。 */
  private resetAuthSession(): void {
    clearQueryCache();
    useAuthStore.getState().logout();
  }

  /** 把 ky 错误、HTTP 错误和网络异常统一转换为 ApiError。 */
  private async normalizeError(error: unknown): Promise<ApiError> {
    if (error instanceof ApiError) return error;
    if (error instanceof HTTPError) {
      let message = `请求失败（${error.response.status}）`;
      let code: number | undefined;

      // ky 2 在填充 error.data 时已经消费了响应体，
      // 这里不要再调用 error.response.json()。
      const payload = error.data as ApiErrorPayload | string | undefined;
      if (typeof payload === "string" && payload.trim()) {
        message = payload;
      } else if (payload && typeof payload === "object") {
        message = payload.msg || message;
        code = payload.code;
      }

      return new ApiError(
        message,
        error.response.status,
        code,
        error.response.headers.get("X-Request-Crypt-Code") ?? undefined,
      );
    }
    return new ApiError(
      error instanceof Error ? error.message : "网络异常，请稍后重试"
    );
  }

  /** 判断响应是否为后端统一信封。 */
  private isApiEnvelope<T>(payload: unknown): payload is ApiEnvelope<T> {
    return (
      typeof payload === "object" &&
      payload !== null &&
      "code" in payload &&
      typeof (payload as { code?: unknown }).code === "number"
    );
  }
}

/** 全局客户端单例，业务 API 直接使用它。 */
export const client = new TenClient();
