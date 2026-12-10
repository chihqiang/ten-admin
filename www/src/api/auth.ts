/**
 * 用户认证与个人资料接口。
 *
 * 所有路径相对于 API_BASE（默认 /api/v1），请求和 401 刷新由 lib/client 统一处理。
 */
import { client } from "@/lib/client";

/** C 端用户账号。与后台 Account 是两套独立身份体系。 */
export interface User {
  /** 用户 ID。 */
  id: number;
  /** 用户组 ID；0 表示未分组。 */
  groupId: number;
  /** 登录用户名，注册后不可修改。 */
  username: string;
  /** 展示昵称。 */
  nickname: string;
  /** 头像 URL。 */
  avatar: string;
  /** 手机号。 */
  phone: string;
  /** 邮箱。 */
  email: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 积分。 */
  points: number;
  /** 余额，单位分。 */
  balance: number;
  /** 最近登录时间。 */
  lastLoginAt: string | null;
  /** 注册时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 登录成功后的会话与用户信息。 */
export interface LoginResult {
  /** 访问令牌。 */
  token: string;
  /** 访问令牌过期时间。 */
  expiresAt: string;
  /** 刷新令牌。 */
  refreshToken: string;
  /** 刷新令牌过期时间。 */
  refreshExpiresAt: string;
  /** 当前用户。 */
  user: User;
}

/** 用户登录设备。 */
export interface UserSession {
  sessionId: string;
  userId: number;
  username: string;
  nickname: string;
  ip: string;
  userAgent: string;
  expiresAt: string;
  lastSeenAt: string;
  createdAt: string;
  current: boolean;
}

/** 用户认证与个人资料接口。 */
export interface AuthConfig {
  captchaEnabled: boolean;
  passkeyEnabled: boolean;
}

export interface CaptchaChallenge {
  captchaId: string;
  image: string;
  expiresIn: number;
}

export const authApi = {
  /** 用户名密码登录。 */
  login(username: string, password: string, captchaId?: string, captchaCode?: string) {
    return client.secureRequest<LoginResult>("/user/auth/login", {
      username, password, captchaId, captchaCode,
    }, { skipAuthRefresh: true });
  },
  /** 登录运行配置。 */
  config() {
    return client.get<AuthConfig>("/site/config");
  },
  /** 获取图形验证码。 */
  captcha() {
    return client.get<CaptchaChallenge>("/user/auth/captcha");
  },
  /** 注册 C 端用户；注册成功后需要再登录。 */
  register(payload: { username: string; password: string; nickname?: string; email?: string; phone?: string; captchaId?: string; captchaCode?: string }) {
    return client.secureRequest<User>("/user/auth/register", payload, { skipAuthRefresh: true });
  },
  /** 查询当前登录用户资料。 */
  profile() {
    return client.get<User>("/user/auth/profile");
  },
  /** 更新当前用户资料；只提交需要变更的字段。 */
  updateProfile(payload: Partial<Pick<User, "nickname" | "avatar" | "phone" | "email">>) {
    return client.put<User>("/user/auth/profile", payload);
  },
  /** 修改当前用户密码。 */
  changePassword(oldPassword: string, newPassword: string) {
    return client.put<{ ok: boolean }>("/user/auth/password", { oldPassword, newPassword });
  },
  /** 退出当前用户会话。 */
  logout() {
    return client.post<{ ok: boolean }>("/user/auth/logout");
  },
  /** 注销当前用户账号；需要当前密码确认。 */
  deleteAccount(password: string) {
    return client.delete<{ ok: boolean }>("/user/auth/account", { password });
  },
  /** 当前用户的登录设备列表。 */
  sessions() {
    return client.get<UserSession[]>("/user/sessions");
  },
  /** 下线指定设备。 */
  revokeSession(sessionId: string) {
    return client.delete<{ ok: boolean }>(`/user/sessions/${sessionId}`);
  },
};
