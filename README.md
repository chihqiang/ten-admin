# ten-admin

> Ten Admin — 开箱即用的 Go 管理后台基础设施，模块化、RBAC、协议化 UI。

通用管理后台：

- 后端：Go 单体 HTTP API + `ten-go`
- 管理台：Next.js 16 App Router
- 用户端：Vue 3 + Vite + Tailwind CSS + Pinia
- 数据库：SQLite / MySQL / PostgreSQL
- 可选：Redis、对象存储、Passkey、支付、签到

## 功能

- JWT 访问令牌 + 刷新令牌轮换 + 服务端会话
- RBAC 角色、菜单、按钮权限码、部门数据范围
- 后台账号、部门、角色、菜单、行政区划管理
- C 端会员、收货地址、登录设备、资产流水
- 审计日志、登录日志、在线会话
- 定时任务、附件管理、仪表盘
- 登录锁定、限流、验证码、密码策略、Passkey
- 通用支付：支付意图、支付 token、余额支付、交易与退款记录
- 会员签到：每日签到、连续天数、积分奖励、后台签到记录

## 快速开始

### 环境

- Go 1.25+
- Node.js 26+、pnpm 12.16+
- SQLite 需要 CGO

### 后端

```bash
go mod download

export JWT_SECRET="$(openssl rand -hex 32)"
export ADMIN_PASSWORD="admin123"

go run .
```

默认监听 `0.0.0.0:8080`。

首次启动会：

- 创建 `./data/admin.db`
- 执行迁移
- 写入种子菜单和权限
- 创建引导管理员

默认账号：

```text
admin / admin123
```

首次登录需要修改密码。

健康检查：

```bash
curl -s http://127.0.0.1:8080/health
```

### 管理台

```bash
cd web
cp .env.example .env.local
pnpm install
pnpm dev
```

打开：

```text
http://localhost:3000/admin/login
```

`/api/v1` 默认代理到 `http://127.0.0.1:8080`。

### 用户端 / 官网

```bash
cd www
pnpm install
pnpm dev
```

打开：

```text
http://localhost:5173
```

开发环境代理 `/api` 到 `http://127.0.0.1:8080`。

## 一体化 Docker 镜像

`Dockerfile` 会把后端、管理台、用户端、Nginx、Supervisor 打到一个镜像。

构建：

```bash
docker build -t zhiqiangwang/app:ten-admin .
```

运行：

```bash
docker run -d --name ten-admin-all -p 80:80 zhiqiangwang/app:ten-admin
```

访问：

```text
用户端：http://127.0.0.1/
管理台：http://127.0.0.1/admin
接口：  http://127.0.0.1/api/v1/site/config
```

默认环境变量：

```text
JWT_SECRET=change-me-at-least-32-bytes-secret
ADMIN_PASSWORD=admin123
```

生产环境必须覆盖：

```bash
docker run -d --name ten-admin-all -p 80:80 -e JWT_SECRET="$(openssl rand -hex 32)" -e ADMIN_PASSWORD="change-me-now" -v ten-admin-data:/app/data zhiqiangwang/app:ten-admin
```

首次启动自动生成：

```text
/app/data/security/dev.pem
```

需要固定密钥时可挂载覆盖。

## 配置

示例：

- [`config.yaml`](config.yaml)
- [`deploy/conf/config.yaml`](deploy/conf/config.yaml)

常用环境变量：

```text
JWT_SECRET
ADMIN_USERNAME
ADMIN_PASSWORD
DB_DRIVER
DB_HOST
DB_PORT
DB_USERNAME
DB_PASSWORD
DB_NAME
REDIS_ENABLED
REDIS_ADDR
APP_PORT
```

生产环境必须修改：

- `jwt.secret`
- 默认管理员密码
- CORS 域名
- `security.trustedProxies`

## 开发与测试

```bash
# 后端
gofmt -l .
go vet ./...
go test ./...

# 管理台
cd web
pnpm typecheck
pnpm lint
pnpm build

# 用户端
cd www
pnpm typecheck
pnpm build
```

## 文档

- 文档索引：[docs/README.md](docs/README.md)
- 开发规范：[docs/development-standards.md](docs/development-standards.md)
- 支付设计：[docs/payment-design.md](docs/payment-design.md)
- 请求加密：[docs/request-crypt-design.md](docs/request-crypt-design.md)
- OAuth2 设计：[docs/oauth2-design.md](docs/oauth2-design.md)
- C 端接口示例：[docs/user-api.http](docs/user-api.http)
- 管理台说明：[web/README.md](web/README.md)
- 用户端说明：[www/README.md](www/README.md)
- Compose 说明：[deploy/compose/README.md](deploy/compose/README.md)
