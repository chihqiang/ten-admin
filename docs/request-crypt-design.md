# 请求加密方案

> 状态：核心加解密、HTTP 中间件、公钥接口、www 登录/注册接入已实现
> 更新时间：2026-12-06

## 1. 背景

后台大部分接口依赖 HTTPS 即可。

但部分敏感请求体可能经过：

- 网关 TLS 终止
- 反向代理访问日志
- 调试代理
- 抓包工具信任中间 CA

请求加密用于保护少量敏感请求体，不替代 HTTPS。

## 2. 边界

只做：

- 敏感请求体加密
- 固定算法
- 密钥版本
- 时间戳和 nonce 防重放
- 路由级启用

不做：

- 全站强制加密
- 隐藏 URL、路径和 Query
- 替代登录态和权限校验
- 客户端私钥身份认证
- 文件上传和 multipart 加密
- 响应加密

## 3. 算法

固定使用：

```text
RSA-OAEP-256
AES-256-GCM
```

不动态协商算法，避免降级。

## 4. 请求信封

```json
{
  "kid": "2026-01",
  "encKey": "base64...",
  "iv": "base64...",
  "data": "base64...",
  "ts": 1760000000,
  "nonce": "random..."
}
```

| 字段 | 说明 |
| --- | --- |
| `kid` | 服务端密钥版本 |
| `encKey` | RSA-OAEP 加密后的 AES-256 密钥 |
| `iv` | AES-GCM 12 字节随机 IV |
| `data` | AES-GCM 密文，包含认证标签 |
| `ts` | Unix 秒级时间戳 |
| `nonce` | 一次性随机字符串 |

`kid`、`ts`、`nonce` 位于密文之外，必须作为 AES-GCM 的附加认证数据（AAD）参与认证，
拼接格式固定为 `kid + "|" + ts + "|" + nonce`。否则截获信封的人可以改写时间戳和
nonce 后重放同一份密文，时间戳校验与 nonce 防重放都会失效。

客户端：

```text
生成 32 字节 AES 密钥
生成 12 字节 IV
生成 ts 与 nonce
以 kid|ts|nonce 作为 AAD，AES-GCM 加密业务参数
RSA-OAEP 加密 AES 密钥
Base64 编码
组装信封
```

服务端：

```text
读取 r.Body
校验大小
解析信封
校验 kid
校验 ts
登记 nonce
RSA-OAEP 解出 AES 密钥
以同一 kid|ts|nonce 作为 AAD 执行 AES-GCM 解密
替换 r.Body
调用原 Handler
```

## 5. 配置

根配置：

```yaml
requestCrypt:
  currentKid: "dev"
  keys:
    - kid: "dev"
      privateKeyFile: "./data/security/dev.pem"
  clockSkew: 1m
  nonceTTL: 5m
  maxBody: 2097152
```

| 参数 | 说明 |
| --- | --- |
| `currentKid` | 当前优先密钥版本 |
| `keys` | 可解密的历史和当前密钥 |
| `clockSkew` | 时间戳允许偏差 |
| `nonceTTL` | nonce 缓存时长 |
| `maxBody` | 信封最大字节数 |

规则：

- `currentKid` 必须存在于 `keys`
- `kid` 必须唯一
- 私钥支持 PKCS#1 / PKCS#8 PEM
- 私钥文件只允许服务进程读取
- 私钥不写入日志、不提交 Git、不通过接口返回

## 6. 生成密钥

使用 OpenSSL：

```bash
mkdir -p data/security

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out data/security/dev.pem

chmod 600 data/security/dev.pem
```

检查：

```bash
openssl pkey -in data/security/dev.pem -check
```

导出公钥核对：

```bash
openssl pkey -in data/security/dev.pem -pubout
```

应用不会自动生成密钥。私钥缺失或解析失败时启动失败。

## 7. 公钥接口

```text
GET /api/v1/security/keys
```

公开、无需登录。

响应经过统一 envelope：

```json
{
  "code": 0,
  "msg": "ok",
  "data": [
    {
      "kid": "dev",
      "alg": "RSA-OAEP-256",
      "publicKey": "-----BEGIN PUBLIC KEY-----..."
    }
  ]
}
```

规则：

- 只返回公钥
- 当前 `kid` 排第一位
- 历史公钥保留用于轮换

## 8. 密钥轮换

服务端发布新 `kid` 后：

```text
旧私钥保留
currentKid 指向新密钥
公钥接口把新 kid 排第一位
```

客户端遇到以下错误时：

```text
ENVELOPE_UNKNOWN_KID
ENVELOPE_DECRYPT_FAILED
```

中间件通过响应头返回错误码：

```text
X-Request-Crypt-Code
```

`TenClient.secureRequest` 会：

```text
清除本地公钥缓存
重新获取 /security/keys
使用新公钥重新加密
只重试一次
```

不会对以下错误重试：

```text
时间戳超窗
nonce 重放
信封过大
请求体业务校验失败
```

## 9. 路由接入

中间件定义在 `middleware`：

```go
decrypt := middleware.RequestCrypt(core.RequestCrypt)
```

挂载到路由：

```go
api.AddRoute(rest.Route{
    Method:  http.MethodPost,
    Path:    "/user/auth/login",
    Handler: sc.UserAuthHandler.Login,
}, rest.WithRouteMiddleware(decrypt))
```

当前已接入：

```text
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/passkeys/login/options
POST /api/v1/auth/passkeys/login
POST /api/v1/user/auth/register
POST /api/v1/user/auth/login
POST /api/v1/user/auth/refresh
```

未接入的接口继续使用普通 JSON。

## 10. 认证顺序

公开登录/注册：

```text
解密中间件
  → Handler
```

已登录接口：

```text
认证
  → 解密中间件
  → 权限校验
  → Handler
```

未认证请求不消耗 RSA 解密资源。

## 11. 错误处理

内部错误码：

```text
ENVELOPE_INVALID
ENVELOPE_UNKNOWN_KID
ENVELOPE_DECRYPT_FAILED
ENVELOPE_CLOCK_SKEW
ENVELOPE_NONCE_REPLAY
ENVELOPE_TOO_LARGE
```

HTTP 映射：

```text
信封过大       → 413
其他解密错误   → 400
```

错误响应不包含私钥、密文片段或堆栈。

## 12. 防重放

```text
ts    在 clockSkew 窗口内
nonce 未使用过
```

Bootstrap 会检查核心 Redis 是否启用：

```text
Redis 启用   → RedisNonceStore
Redis 未启用 → MemoryNonceStore
```

Redis 使用原子命令：

```text
SET request-crypt:nonce:{nonce} 1 NX EX {nonceTTL}
```

多实例部署必须启用 Redis，否则 nonce 只在单进程内有效。

## 13. 调试

不提供请求参数关闭加密。

开发建议：

- 使用独立开发密钥
- 中间件单测直接构造信封
- 生产日志禁止输出明文
- 使用 `go test ./core/crypt ./middleware` 验证加解密

## 14. 安全边界

可以保护：

- 请求体不进入代理明文日志
- TLS 终止后的额外保护

不能保护：

- 客户端设备被完全控制
- 加密前的明文
- 认证和权限漏洞
- 未挂载中间件的接口
- 业务滥用

仍然必须做好：

```text
HTTPS
HSTS
Token
权限校验
限流
审计
输入校验
```
