import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

export interface OAuthConsentItem {
  id: number;
  subjectType: string;
  subjectId: number;
  subjectName: string;
  clientId: string;
  clientName: string;
  scope: string;
  createdAt: string;
}

export interface OAuthTokenItem {
  id: number;
  tokenHash: string;
  subjectType: string;
  subjectId: number;
  subjectName: string;
  clientId: string;
  clientName: string;
  scopes: string;
  expiresAt: string;
  revokedAt: string;
  createdAt: string;
  status: string;
}

export function listOAuthConsents(params: { page: number; size: number; keyword?: string }) {
  const search = new URLSearchParams({ page: String(params.page), size: String(params.size) });
  if (params.keyword) search.set("keyword", params.keyword);
  return client.get<PageResult<OAuthConsentItem>>(`oauth-consents?${search}`);
}

export interface OAuthRefreshTokenItem {
  id: number;
  tokenHash: string;
  subjectType: string;
  subjectId: number;
  subjectName: string;
  clientId: string;
  clientName: string;
  scopes: string;
  familyId: string;
  expiresAt: string;
  rotatedAt: string;
  revokedAt: string;
  createdAt: string;
  status: string;
}

export function listOAuthRefreshTokens(params: { page: number; size: number; keyword?: string }) {
  const search = new URLSearchParams({ page: String(params.page), size: String(params.size) });
  if (params.keyword) search.set("keyword", params.keyword);
  return client.get<PageResult<OAuthRefreshTokenItem>>(`oauth-refresh-tokens?${search}`);
}

export function revokeOAuthRefreshToken(id: number) {
  return client.delete<{ ok: boolean }>(`oauth-refresh-tokens/${id}`);
}

export function revokeOAuthConsent(id: number) {
  return client.delete<{ ok: boolean }>(`oauth-consents/${id}`);
}

export function listOAuthTokens(params: { page: number; size: number; keyword?: string }) {
  const search = new URLSearchParams({ page: String(params.page), size: String(params.size) });
  if (params.keyword) search.set("keyword", params.keyword);
  return client.get<PageResult<OAuthTokenItem>>(`oauth-tokens?${search}`);
}

export function revokeOAuthToken(id: number) {
  return client.delete<{ ok: boolean }>(`oauth-tokens/${id}`);
}
