import type { NextConfig } from "next";

const apiTarget = process.env.API_PROXY_TARGET ?? "http://127.0.0.1:8080";

const nextConfig: NextConfig = {
  output: "standalone",
  // 管理台挂在 /admin 下，用户端占用根路径。
  basePath: "/admin",
  allowedDevOrigins: ["127.0.0.1", "localhost"],
  async redirects() {
    return [
      {
        // 管理台挂在 /admin，根路径直接跳转。
        source: "/",
        destination: "/admin",
        basePath: false,
        permanent: false,
      },
    ];
  },
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: `${apiTarget}/api/v1/:path*`,
        // API 始终挂在根路径，不跟随管理台 /admin 前缀。
        basePath: false,
      },
    ];
  },
};

export default nextConfig;
