# 一体化镜像：Go 后端 + Next 管理台 + www 静态站 + Nginx + Supervisor
# 构建：docker build -t zhiqiangwang/app:ten-admin .
# 运行：docker run -d --name ten-admin-all -p 80:80 -e JWT_SECRET="$(openssl rand -hex 32)" -e PAYMENT_TOKEN_SECRET="$(openssl rand -hex 32)" -e ADMIN_PASSWORD="admin1234" -v ten-admin-data:/app/data zhiqiangwang/app:ten-admin

FROM golang:1.25-alpine AS go-builder

WORKDIR /src

RUN apk add --no-cache build-base ca-certificates tzdata

# 在下载依赖之前设置镜像源，否则该层不会使用它。
ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/ten-admin .

FROM node:26.4.0-alpine AS web-builder

WORKDIR /app

RUN npm install -g pnpm@12.16.1

COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY web/ ./

ENV NEXT_TELEMETRY_DISABLED=1

RUN pnpm build

FROM node:26.4.0-alpine AS www-builder

WORKDIR /app

RUN npm install -g pnpm@12.16.1

COPY www/package.json www/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY www/ ./

ENV VITE_API_BASE_URL=/api/v1

RUN pnpm build

FROM node:26.4.0-alpine AS runtime

RUN apk add --no-cache ca-certificates tzdata nginx supervisor openssl && mkdir -p /run/nginx /usr/share/nginx/html

WORKDIR /app

COPY --from=go-builder /out/ten-admin ./ten-admin
COPY --from=web-builder /app/.next/standalone ./web
COPY --from=web-builder /app/.next/static ./web/.next/static
COPY --from=web-builder /app/public ./web/public
COPY --from=www-builder /app/dist /usr/share/nginx/html

COPY deploy/all-in-one/nginx.conf /etc/nginx/http.d/default.conf
COPY deploy/all-in-one/supervisord.conf /etc/supervisord.conf
COPY deploy/all-in-one/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY deploy/conf/config.yaml /app/config.yaml

RUN chmod +x /app/ten-admin /usr/local/bin/entrypoint.sh && mkdir -p /app/data/uploads /app/data/security

ENV TZ=Asia/Shanghai

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=60s --retries=3 CMD wget -qO- http://127.0.0.1/health >/dev/null || exit 1

CMD ["/usr/local/bin/entrypoint.sh"]
