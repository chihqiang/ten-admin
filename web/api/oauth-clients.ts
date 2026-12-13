import { client } from "@/lib/client";

/** OAuth 客户端。 */
export interface OAuthClient {
  clientId: string;
  name: string;
  secretSet: boolean;
  redirectUris: string[];
  scopes: string[];
  grantTypes: string[];
  subjectTypes: string[];
  pkceRequired: boolean;
  status: number;
  consentCount: number;
  accessCount: number;
  refreshCount: number;
  lastAuthAt: string;
  createdAt: string;
  updatedAt: string;
}

/** 创建或更新 OAuth 客户端。 */
export interface OAuthClientPayload {
  clientId: string;
  name: string;
  redirectUris: string[];
  scopes: string[];
  grantTypes: string[];
  subjectTypes: string[];
  pkceRequired: boolean;
  status: number;
}

/** 创建结果包含一次性 secret。 */
export interface OAuthClientCreated {
  client: OAuthClient;
  clientSecret: string;
}

export interface OAuthClientOptions {
  subjectTypes: string[];
  grantTypes: string[];
  scopes: string[];
}

export function getOAuthClientOptions(subjectType: string) {
  return client.get<OAuthClientOptions>(`oauth-clients/options?subjectType=${encodeURIComponent(subjectType)}`);
}

export function listOAuthClients(params: { page: number; size: number }) {
  const search = new URLSearchParams({ page: String(params.page), size: String(params.size) });
  return client.get<import("@/lib/client").PageResult<OAuthClient>>(`oauth-clients?${search}`);
}

export function createOAuthClient(payload: OAuthClientPayload) {
  return client.post<OAuthClientCreated>("oauth-clients", payload);
}

export function updateOAuthClient(clientId: string, payload: OAuthClientPayload) {
  return client.put<OAuthClient>(`oauth-clients/${encodeURIComponent(clientId)}`, payload);
}

export function deleteOAuthClient(clientId: string) {
  return client.delete<{ ok: boolean }>(`oauth-clients/${encodeURIComponent(clientId)}`);
}

export function rotateOAuthClientSecret(clientId: string) {
  return client.post<{ clientSecret: string }>(`oauth-clients/${encodeURIComponent(clientId)}/secret`);
}
