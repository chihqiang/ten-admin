# 开发环境

`compose.yml` 只启动基础服务：

```text
MySQL
Redis
Jaeger
```

不构建、不启动后端、管理台和用户端。应用进程在宿主机运行，连接 `127.0.0.1`。

Compose 项目名为 `ten-admin-dev`，不会和本地已有的 `deploy` 项目、数据卷混用。

启动：

```bash
docker compose -f deploy/compose/compose.yml up -d
```

查看状态：

```bash
docker compose -f deploy/compose/compose.yml ps
```

基础服务：

```text
MySQL:      127.0.0.1:3306
  数据库:   ten_admin
  账号:     ten_admin
  密码:     ten_admin123

Redis:      127.0.0.1:6379
  开发环境不启用密码

Jaeger UI:  http://127.0.0.1:16686
OTLP gRPC:  http://127.0.0.1:4317
OTLP HTTP:  http://127.0.0.1:4318
```

数据目录：

```text
deploy/compose/data/mysql
deploy/compose/data/redis
```

应用本地运行：

```bash
# 后端（按根目录 config.yaml 或环境变量连接基础服务）
go run .

# 管理台
cd web
pnpm dev

# 用户端/官网
cd www
pnpm dev
```

本地开发地址：

```text
管理台:  http://localhost:3000/admin/login
用户端:  http://localhost:5173
后端:    http://127.0.0.1:8080
```

注意：Jaeger 仅作为开发环境基础服务，不持久化链路数据。
