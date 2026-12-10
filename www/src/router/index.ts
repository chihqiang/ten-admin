import { createRouter, createWebHistory } from "vue-router";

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

/** 登录态校验：受保护页面先恢复本地会话，必要时刷新资料。 */
router.beforeEach(async (to) => {
  const auth = useAuthStore();
  auth.hydrate();

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: "login", query: { redirect: to.fullPath } };
  }
  if (to.meta.guest && auth.isAuthenticated) return { name: "user-dashboard" };
  if (to.meta.requiresAuth && !auth.user) {
    try {
      await auth.refreshProfile();
    } catch {
      return { name: "login", query: { redirect: to.fullPath } };
    }
  }
  return true;
});

export default router;
