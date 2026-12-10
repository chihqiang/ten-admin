/**
 * 认证与会话 API。
 *
 * 提供账号密码/Passkey 登录、登录配置、验证码、当前账号资料、密码修改、
 * 退出登录，以及基于刷新令牌的多标签页会话续期。
 */

import { ApiError, client } from "@/lib/client";
import { refreshSession } from "@/lib/session";

/** 后台账号状态。 */
export const AccountStatus = {
  /** 禁用。 */
  Disabled: 0,
  /** 启用。 */
  Enabled: 1,
} as const;

/** 后台账号状态取值。 */
export type AccountStatus = (typeof AccountStatus)[keyof typeof AccountStatus];

/** 后台账号。 */
export interface Account {
  /** 账号 ID。 */
  id: number;
  /** 登录用户名。 */
  username: string;
  /** 昵称。 */
  nickname: string;
  /** 邮箱。 */
  email: string;
  /** 手机号。 */
  phone: string;
  /** 头像 URL。 */
  avatar: string;
  /** 状态：0 禁用，1 启用。 */
  status: AccountStatus;
  /** 是否要求下次登录修改密码。 */
  mustChangePassword: boolean;
  /** 密码最近修改时间；从未修改为 null。 */
  passwordChangedAt?: string | null;
  /** 所属部门 ID；0 表示未分配部门。 */
  deptId: number;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 账号密码登录请求。 */
export interface LoginPayload {
  /** 登录用户名。 */
  username: string;
  /** 登录密码。 */
  password: string;
  /** 图形验证码 ID；启用验证码时必填。 */
  captchaId?: string;
  /** 图形验证码内容；启用验证码时必填。 */
  captchaCode?: string;
}

/** 登录结果只含会话与账号；权限、菜单与 super 由 profile 接口返回。 */
export interface LoginResult {
  /** 访问令牌。 */
  token: string;
  /** 访问令牌过期时间。 */
  expiresAt: string;
  /** 刷新令牌。 */
  refreshToken: string;
  /** 刷新令牌过期时间。 */
  refreshExpiresAt: string;
  /** 当前登录账号。 */
  account: Account;
}

/** 登录运行期配置。 */
export interface AuthConfig {
  /** 是否启用图形验证码。 */
  captchaEnabled: boolean;
  /** 是否启用 Passkey 登录。 */
  passkeyEnabled: boolean;
}

/** 图形验证码挑战。 */
export interface CaptchaChallenge {
  /** 验证码 ID，登录时回传。 */
  captchaId: string;
  /** 验证码图片，通常为 data URL。 */
  image: string;
  /** 有效期，单位秒。 */
  expiresIn: number;
}

/** 当前账号可见的菜单节点。 */
export interface MenuNode {
  /** 菜单 ID。 */
  id: number;
  /** 父菜单 ID；0 表示根节点。 */
  parentId: number;
  /** 菜单名称。 */
  name: string;
  /** 权限码；目录/菜单可为空。 */
  permission: string;
  /** 前端路由路径。 */
  path: string;
  /** 图标名称。 */
  icon: string;
  /** 前端组件路径。 */
  component: string;
  /** 重定向路径。 */
  redirect: string;
  /** 是否在侧边栏隐藏。 */
  hidden: boolean;
  /** 是否启用页面缓存。 */
  keepAlive: boolean;
  /** 菜单类型：1 菜单，2 按钮。 */
  type: number;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 子菜单。 */
  children?: MenuNode[];
  /** 创建时间。 */
  createdAt?: string;
  /** 更新时间。 */
  updatedAt?: string;
}

/** 当前账号的完整授权信息。 */
export interface ProfileResult {
  /** 当前账号。 */
  account: Account;
  /** 角色编码列表。 */
  roles: string[];
  /** 权限码列表。 */
  permissions: string[];
  /** 可见菜单树。 */
  menus: MenuNode[];
  /** 是否拥有超级角色；与后端 authz.superRoles 对齐。 */
  super: boolean;
}

/** 修改当前账号密码请求。 */
export interface ChangePasswordPayload {
  /** 原密码。 */
  oldPassword: string;
  /** 新密码。 */
  newPassword: string;
}

/** 更新当前账号资料请求。 */
export interface UpdateProfilePayload {
  /** 昵称。 */
  nickname: string;
  /** 邮箱。 */
  email: string;
  /** 手机号。 */
  phone: string;
  /** 头像 URL。 */
  avatar: string;
}

/** Passkey 展示信息。 */
export interface PasskeyView {
  /** Passkey ID。 */
  id: number;
  /** Passkey 名称。 */
  name: string;
  /** 创建时间。 */
  createdAt: string;
  /** 最近使用时间；从未使用为 null。 */
  lastUsedAt?: string | null;
}

/** Passkey 注册/登录参数。 */
export interface PasskeyOptionsResponse {
  /** 挑战 ID，完成注册/登录时回传。 */
  challengeId: string;
  /** WebAuthn PublicKeyCredentialCreationOptions/RequestOptions。 */
  publicKey: Record<string, unknown>;
}

/** 是否因为登录态失效而失败。 */
export function isUnauthorized(error: unknown) {
  return error instanceof ApiError && error.status === 401;
}

client.setRefreshHandler(refreshSession);

/** 账号密码登录。 */
export function login(payload: LoginPayload) {
  return client.secureRequest<LoginResult>("auth/login", payload, { skipAuthRefresh: true });
}

/** 读取公开的登录运行期配置。 */
export function getSiteConfig() {
  return client.get<AuthConfig>("site/config", { skipAuthRefresh: true });
}

/** 获取登录图形验证码。 */
export function getCaptcha() {
  return client.get<CaptchaChallenge>("auth/captcha");
}

/** 获取当前账号、角色、权限和菜单。 */
export function getProfile() {
  return client.get<ProfileResult>("auth/profile");
}

/** 修改当前账号密码。 */
export function changePassword(payload: ChangePasswordPayload) {
  return client.put<{ ok: boolean }>("auth/password", payload);
}

/** 退出当前会话。 */
export function logout() {
  return client.post<{ ok: boolean }>("auth/logout");
}

/** 更新当前账号资料。 */
export function updateProfile(payload: UpdateProfilePayload) {
  return client.put<Account>("auth/profile", payload);
}

/** 退出当前账号的全部会话。 */
export function logoutAll() {
  return client.post<{ ok: boolean }>("auth/logout-all");
}

/** 获取 Passkey 注册参数。 */
export function getPasskeyRegisterOptions(password: string) {
  return client.post<PasskeyOptionsResponse>("auth/passkeys/register/options", { password });
}

/** 完成 Passkey 注册。 */
export function registerPasskey(payload: {
  challengeId: string;
  name: string;
  credential: unknown;
}) {
  return client.post<PasskeyView>("auth/passkeys/register", payload);
}

/** 获取 Passkey 登录参数。 */
export function getPasskeyLoginOptions(username: string) {
  return client.secureRequest<PasskeyOptionsResponse>("auth/passkeys/login/options", { username }, { skipAuthRefresh: true });
}

/** 使用 Passkey 登录。 */
export function loginWithPasskey(payload: {
  challengeId: string;
  credential: unknown;
}) {
  return client.secureRequest<LoginResult>("auth/passkeys/login", payload, { skipAuthRefresh: true });
}

/** 查询当前账号的 Passkey 列表。 */
export function listPasskeys() {
  return client.get<PasskeyView[]>("auth/passkeys");
}

/** 删除当前账号的 Passkey。 */
export function deletePasskey(id: number, password: string) {
  return client.delete<{ ok: boolean }>(`auth/passkeys/${id}`, { password });
}
