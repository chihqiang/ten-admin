# OAuth2 设计

ten-admin 作为 OAuth2 授权服务器，支持 C 端用户和后台账号作为授权主体。

## 1. 支持范围

已实现：

```text
Authorization Code
PKCE S256
Refresh Token
Opaque Access Token
Token Revoke
UserInfo
Authorization Server Metadata
OIDC id_token
JWKS
```

暂不支持：

```text
Implicit
Resource Owner Password
Client Credentials
Device Code
动态客户端注册
```

## 2. 授权主体

```text
user      C 端用户
account   后台账号
```

Token 中的主体标识：

```text
user:123
account:1
```

OAuth access token 只代表授权主体，不能调用后台管理 API。

## 3. 端点

```text
GET  /.well-known/oauth-authorization-server
GET  /.well-known/openid-configuration
GET  /.well-known/jwks.json
GET  /admin/oauth/authorize
GET  /admin/oauth/logout
POST /api/v1/oauth/authorize
POST /oauth/token
POST /oauth/revoke
POST /oauth/introspect
GET  /oauth/userinfo
```

### 管理台授权页

```text
/admin/oauth/authorize
```

页面读取：

```text
client_id
redirect_uri
response_type
scope
state
code_challenge
code_challenge_method
```

用户登录后确认授权。

### 授权 API

```http
POST /api/v1/oauth/authorize
Authorization: Bearer <登录 token>
```

请求：

```json
{
  "clientId": "admin-client",
  "redirectUri": "https://app.example.com/callback",
  "responseType": "code",
  "scope": "account:profile",
  "state": "state-1",
  "codeChallenge": "S256 challenge",
  "codeChallengeMethod": "S256",
  "consented": false
}
```

需要确认时返回：

```json
{
  "consentRequired": true,
  "clientName": "Admin Client",
  "scopes": ["account:profile"]
}
```

确认后返回：

```json
{
  "consentRequired": false,
  "redirectUrl": "https://app.example.com/callback?code=...&state=state-1",
  "scopes": ["account:profile"]
}
```

## 4. 授权流程

```text
第三方跳转 /admin/oauth/authorize
→ 管理台登录
→ 展示客户端名称和 scope
→ 用户同意
→ 后端签发授权码
→ 回调 redirect_uri?code=...&state=...
→ 第三方后端调用 /oauth/token
→ 获取 access_token 和 refresh_token
```

授权码规则：

```text
60 秒有效
一次性使用
只保存 SHA-256
绑定 client_id
绑定 redirect_uri
绑定 subject_type / subject_id
绑定 scope
绑定 PKCE challenge
```

## 5. Token

### authorization_code

```http
POST /oauth/token
Content-Type: application/x-www-form-urlencoded
```

```text
grant_type=authorization_code
code=...
redirect_uri=...
client_id=...
client_secret=...
code_verifier=...
```

### refresh_token

```text
grant_type=refresh_token
refresh_token=...
client_id=...
client_secret=...
```

响应：

```json
{
  "access_token": "...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "...",
  "scope": "openid account:profile",
  "id_token": "..."
}
```

申请 `openid` scope 时返回 RS256 `id_token`，并回传授权请求中的 `nonce`。

`id_token` 包含：

```text
iss
sub
aud
iat
exp
nonce
sid
auth_time
```

按 scope 追加：

```text
name
preferred_username
email
phone_number
```

规则：

```text
access_token 1 小时
refresh_token 30 天
数据库只保存 hash
refresh_token 每次刷新轮换
刷新令牌重放时撤销整个 family
```

## 6. UserInfo

```http
GET /oauth/userinfo
Authorization: Bearer <access_token>
```

返回：

```json
{
  "sub": "account:1",
  "username": "admin",
  "nickname": "管理员",
  "email": "admin@example.com",
  "phone": ""
}
```

## 6.1 Introspect

```http
POST /oauth/introspect
```

```text
token=...
client_id=...
client_secret=...
```

要求客户端认证，返回：

```json
{
  "active": true,
  "client_id": "client",
  "sub": "account:1",
  "scope": "account:profile",
  "token_type": "Bearer",
  "exp": 1700000000,
  "iat": 1700000000
}
```

无效或不属于该客户端的令牌返回：

```json
{ "active": false }
```

## 7. Revoke

```http
POST /oauth/revoke
```

```text
token=...
```

同时尝试撤销访问令牌和刷新令牌。

## 8. 客户端配置

每个客户端包含：

```text
client_id
client_secret_hash
name
subject_types
status
```

关联表：

```text
ten_oauth_client_redirect_uris
ten_oauth_client_scopes
ten_oauth_client_grant_types
```

### Redirect URI

授权时精确匹配已登记地址，不支持通配符。

### Scope

客户端允许的 scope 存在关联表，授权请求的 scope 必须是其子集。

Scope 目录和 claim 映射由代码维护：

```text
core/permission/oauth_scope.go
```

新增 scope 需要随版本发布。

### Grant Type

客户端允许的 grant_type 存在关联表。

当前支持：

```text
authorization_code
refresh_token
```

### Subject Types

空格分隔：

```text
user
account
user account
```

决定客户端可以授权哪类主体。

## 9. 数据表

```text
ten_oauth_clients
ten_oauth_client_scopes
ten_oauth_client_redirect_uris
ten_oauth_client_grant_types
ten_oauth_authorization_codes
ten_oauth_consents
ten_oauth_access_tokens
ten_oauth_access_token_scopes
ten_oauth_refresh_tokens
ten_oauth_refresh_token_scopes
```

模型统一定义在：

```text
model/oauth.go
```

## 10. 代码位置

```text
core/repository/oauth/
core/oidc/
core/permission/oauth_scope.go
logic/common/oauth.go
logic/admin/oauth.go
logic/admin/oauth_grant.go
logic/admin/oauth_cleanup.go
handler/common/oauth.go
handler/admin/oauth.go
handler/admin/oauth_grant.go
route/common.go
route/admin.go
web/app/oauth/authorize/page.tsx
web/app/oauth/logout/page.tsx
```

## 11. 安全约束

```text
必须 HTTPS，localhost 例外
redirect_uri 精确匹配
PKCE S256
state 原样返回
client_secret 只存 hash
access/refresh token 只存 hash
授权码一次性
refresh token 轮换
刷新令牌重放撤销 family
OAuth token 与后台登录 token 分离
Account scope 不使用 RBAC 权限码
授权码先校验 redirect_uri/PKCE 再消费
token 端点按 IP + client_id 限流
authorize 端点按 IP 限流
userinfo 按 scope 返回字段
删除客户端时撤销关联令牌和授权
```

## 11.1 OIDC

发现端点：

```text
/.well-known/openid-configuration
/.well-known/jwks.json
```

配置：

```yaml
security:
  oidc:
    enabled: true
    issuer: https://admin.example.com
    kid: oidc-2
    keys:
      - kid: oidc-2
        privateKeyFile: data/security/oidc-2.pem
      - kid: oidc-1
        privateKeyFile: data/security/oidc-1.pem
```

`issuer` 必须与外部访问地址一致，否则客户端校验 `iss` 会失败。

启用 OIDC 前必须显式生成并挂载签名私钥；密钥缺失时启动会失败，不会在
进程内自动生成（避免重启换钥和多实例签发互不信任的 id_token）。

使用 OpenSSL 生成私钥：

```bash
mkdir -p data/security
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out data/security/oidc.pem
chmod 600 data/security/oidc.pem
```

检查公钥：

```bash
openssl pkey -in data/security/oidc.pem -pubout
```

轮换时新增一个密钥并把 `kid` 指向新密钥；旧密钥留在 `keys` 列表中。JWKS 会同时发布新旧公钥，旧 token 在过期前仍可验证，新 token 使用当前 `kid` 签发。

## 11.2 清理与授权复用

内置任务：

```text
oauth.cleanup
```

定期清理：

```text
过期授权码
过期或已撤销的 access_token
过期或已撤销的 refresh_token
```

已有的 consent 覆盖当前请求 scope 时，不再重复弹出授权确认；scope 扩大时才重新确认。

## 11.3 OIDC 登出

```text
/admin/oauth/logout?client_id=...&post_logout_redirect_uri=...&state=...
```

流程：

```text
校验 client_id
校验 post_logout_redirect_uri 是否在客户端回调地址中
结束当前后台会话
回跳并带回 state
```

Discovery 返回：

```text
end_session_endpoint
```

## 12. 后台管理

```text
开放平台
  ├─ OAuth 客户端
  ├─ 用户授权
  └─ 访问令牌 / 刷新令牌
```

Scope 目录由代码内置，新增 scope 需要随版本发布。

后台路由经过统一的写操作审计中间件。

## 13. 当前未完成

```text
C 端用户授权页
```
