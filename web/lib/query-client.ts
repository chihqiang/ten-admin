import { QueryClient } from "@tanstack/react-query";

/**
 * 全局唯一的 QueryClient。
 *
 * 放在模块级是为了让非 React 代码（401 处理、登出、登录）也能清理缓存；
 * 仅清理客户端缓存，不参与 SSR 数据获取。
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
      staleTime: 30_000,
    },
  },
});

/** 清空所有查询缓存，用于登出或切换账号，避免上一个账号的数据残留。 */
export function clearQueryCache() {
  void queryClient.cancelQueries();
  queryClient.clear();
}
