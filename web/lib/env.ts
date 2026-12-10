/** 前端运行期环境配置。 */
export const env = {
  apiBaseUrl: (process.env.NEXT_PUBLIC_API_URL ?? "/api/v1").replace(/\/$/, "")
} as const;
