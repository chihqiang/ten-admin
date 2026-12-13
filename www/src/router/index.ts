import { createRouter, createWebHistory } from "vue-router";

import { ApiError, client } from "@/lib/client";
import { useAuthStore } from "@/stores/auth";

/** 用户端路由：官网、登录注册、个人中心。 */
const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) return savedPosition;
    if (to.hash) return { el: to.hash, behavior: "smooth" };
    return { top: 0 };
  },
  routes: [
    // 官网页
    { path: "/", name: "home", component: () => import("@/views/home/HomeView.vue") },
    // 未登录入口
    { path: "/pay/:token", name: "public-payment", component: () => import("@/views/payment/PaymentView.vue") },
    { path: "/login", name: "login", component: () => import("@/views/auth/LoginView.vue"), meta: { guest: true } },
    { path: "/register", name: "register", component: () => import("@/views/auth/RegisterView.vue"), meta: { guest: true } },
    // 登录后的用户中心
    {
      path: "/user",
      component: () => import("@/layouts/UserLayout.vue"),
      meta: { requiresAuth: true },
      children: [
        { path: "", name: "user-dashboard", component: () => import("@/views/user/dashboard/DashboardView.vue") },
        { path: "profile", name: "user-profile", component: () => import("@/views/user/profile/ProfileView.vue") },
        { path: "addresses", name: "user-addresses", component: () => import("@/views/user/addresses/AddressesView.vue") },
        { path: "assets", name: "user-assets", component: () => import("@/views/user/assets/AssetsView.vue") },
        { path: "checkin", name: "user-checkin", component: () => import("@/views/user/checkin/CheckinView.vue") },
      ],
    },
    // 兜底 404
    { path: "/:pathMatch(.*)*", name: "not-found", component: () => import("@/views/errors/NotFoundView.vue") },
  ],
});

// 刷新令牌确认失效（401）时统一清理 Pinia 并跳转登录页。回调里惰性
// 获取 store，避免路由模块在 Pinia 安装前就被求值。
client.setUnauthorizedHandler(() => {
  const auth = useAuthStore();
  auth.clear();
  const current = router.currentRoute.value;
  if (current.name !== "login") {
    void router.replace({ name: "login", query: { redirect: current.fullPath } });
  }
});

/** 登录态校验：受保护页面先恢复本地会话，必要时刷新资料。 */
router.beforeEach(async (to) => {  const auth = useAuthStore();
  auth.hydrate();

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: "login", query: { redirect: to.fullPath } };
  }
  if (to.meta.guest && auth.isAuthenticated) return { name: "user-dashboard" };
  if (to.meta.requiresAuth && !auth.user) {
    try {
      await auth.refreshProfile();
    } catch (error) {
      // 只有确认会话失效才跳登录；网络/5xx 保留会话，让页面展示错误。
      if (error instanceof ApiError && error.status === 401) {
        return { name: "login", query: { redirect: to.fullPath } };
      }
    }
  }
  return true;
});

export default router;
