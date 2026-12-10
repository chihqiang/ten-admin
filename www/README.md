# Ten Admin WWW

Ten Admin 用户端与官网，技术栈：

- Vue 3
- Vite
- TypeScript
- Tailwind CSS 4
- Pinia
- Vue Router
- `@lucide/vue`

## 开发

```bash
cd www
pnpm install
pnpm dev
```

默认地址 `http://127.0.0.1:5173`，开发服务器会把 `/api` 代理到 `http://127.0.0.1:8080`。

如需修改后端地址：

```bash
VITE_API_BASE_URL=http://127.0.0.1:8080/api/v1 pnpm dev
```

## 页面

```text
/               官网首页
/login          用户登录
/register       用户注册
/user           个人中心概览
/user/assets    资产流水
/user/checkin   每日签到
/user/profile   个人资料
/user/security  账户安全
/user/addresses 收货地址
```

## 构建

```bash
pnpm typecheck
pnpm build
```

构建产物在 `dist/`，默认 API 前缀为 `/api/v1`，生产环境建议与后端同域部署或配置反向代理。

## Docker

```bash
docker build -f ../Dockerfile.www -t ten-admin-www ..
docker run --rm -p 3001:80   -e API_UPSTREAM=http://host.docker.internal:8080   ten-admin-www
```

Compose 开发环境：

```bash
docker compose -f deploy/compose/compose.yml up -d --build www
```

访问 `http://127.0.0.1:3001`。Nginx 会把 `/api` 和 `/uploads` 代理到后端，其他路径回退到 `index.html`。
