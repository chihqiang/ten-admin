import { jwtDecode } from "jwt-decode";

interface AccessTokenPayload {
  sid?: string;
}

/** 从 JWT 中读取会话 ID。 */
export function getSessionId(token: string | null | undefined) {
  if (!token) return null;
  try {
    const payload = jwtDecode<AccessTokenPayload>(token);
    return payload.sid ?? null;
  } catch {
    return null;
  }
}
