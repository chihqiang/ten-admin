# Ten Admin Web

## 技术栈

- Node.js 26+
- Next.js 16
- React 19
- TypeScript
- Tailwind CSS 4
- shadcn/ui
- React Hook Form + Zod
- TanStack Query
- ky
- Zustand
- Sonner
- Lucide React

## 开发

```bash
cp .env.example .env.local
pnpm install
pnpm dev
```

默认地址：

```text
http://localhost:3000/admin/login
```

## 环境变量

```bash
NEXT_PUBLIC_API_URL=/api/v1
API_PROXY_TARGET=http://127.0.0.1:8080
```

## 检查

```bash
pnpm typecheck
pnpm lint
pnpm build
```
