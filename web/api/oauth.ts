import { client } from "@/lib/client";

/** OAuth2 授权请求。 */
export interface OAuthAuthorizeParams {
  clientId: string;
  redirectUri: string;
  responseType: string;
  scope: string;
  state?: string;
  codeChallenge?: string;
  codeChallengeMethod?: string;
  nonce?: string;
  consented?: boolean;
  consentToken?: string;
}

/** OAuth2 授权结果。 */
export interface OAuthAuthorizeResult {
  consentRequired: boolean;
  clientName?: string;
  scopes?: string[];
  redirectUrl?: string;
  consentToken?: string;
}

/** 校验 OIDC 登出回跳地址。 */
export function validateOAuthLogout(clientId: string, postLogoutRedirectUri: string) {
  return client.post<{ ok: boolean }>("oauth/logout/validate", { clientId, postLogoutRedirectUri });
}

/** 提交 OAuth2 授权确认。 */
export function authorizeOAuth(params: OAuthAuthorizeParams) {
  return client.post<OAuthAuthorizeResult>("oauth/authorize", params);
}
