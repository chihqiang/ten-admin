<script setup lang="ts">
/** 个人中心布局：站点头部、面包屑、账户菜单和内容区。 */
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { CalendarCheck, ChevronRight, LayoutDashboard, LogOut, MapPin, Menu, ShieldCheck, Wallet, X } from "@lucide/vue";

import BrandMark from "@/components/brand/BrandMark.vue";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const router = useRouter();
const sidebarOpen = ref(false);

const nav = [
  { to: "/user", label: "账户概览", icon: LayoutDashboard, exact: true },
  { to: "/user/assets", label: "资产流水", icon: Wallet },
  { to: "/user/checkin", label: "每日签到", icon: CalendarCheck },
  { to: "/user/addresses", label: "收货地址", icon: MapPin },
  { to: "/user/profile", label: "个人资料", icon: ShieldCheck },
];

const initials = computed(() => (auth.displayName || "U").slice(0, 1).toUpperCase());

/** 判断菜单是否处于激活状态。 */
function isActive(item: (typeof nav)[number]) {
  return item.exact ? router.currentRoute.value.path === item.to : router.currentRoute.value.path.startsWith(item.to);
}

/** 退出并回到登录页。 */
async function logout() {
  await auth.logout();
  await router.replace("/login");
}
</script>

<template>
  <div class="min-h-screen bg-[#f6f8fc]">
    <header class="sticky top-0 z-40 border-b border-ink-100 bg-white/90 backdrop-blur-xl">
      <div class="container-page flex h-16 items-center justify-between">
        <div class="flex items-center gap-3">
          <button class="grid size-9 place-items-center rounded-lg text-ink-500 hover:bg-ink-100 lg:hidden" aria-label="打开菜单" @click="sidebarOpen = true"><Menu class="size-5" /></button>
          <BrandMark />
        </div>
        <div class="flex items-center gap-4">
          <RouterLink to="/" class="hidden text-sm text-ink-500 hover:text-ink-900 sm:block">官网首页</RouterLink>
          <span class="hidden h-4 w-px bg-ink-200 sm:block" />
          <div class="flex items-center gap-2">
            <span class="grid size-8 place-items-center overflow-hidden rounded-full bg-brand-600 text-xs font-semibold text-white">
              <img v-if="auth.user?.avatar" :src="auth.user.avatar" alt="" class="size-full object-cover" />
              <span v-else>{{ initials }}</span>
            </span>
            <span class="max-w-28 truncate text-sm font-medium text-ink-700">{{ auth.displayName }}</span>
            <ChevronRight class="hidden size-3.5 text-ink-300 sm:block" />
          </div>
        </div>
      </div>
    </header>

    <div class="border-b border-ink-100 bg-white">
      <div class="container-page flex h-11 items-center gap-1.5 text-xs text-ink-400">
        <RouterLink to="/" class="hover:text-ink-900">首页</RouterLink>
        <ChevronRight class="size-3" />
        <span class="text-ink-600">个人中心</span>
      </div>
    </div>

    <div class="container-page flex gap-5 py-6">
      <aside class="sticky top-24 hidden h-fit w-56 shrink-0 lg:block">
        <div class="overflow-hidden rounded-xl border border-ink-100 bg-white">
          <div class="border-b border-ink-50 p-4">
            <div class="flex items-center gap-3">
              <span class="grid size-11 shrink-0 place-items-center overflow-hidden rounded-full bg-gradient-to-br from-brand-500 to-brand-700 text-sm font-semibold text-white">
                <img v-if="auth.user?.avatar" :src="auth.user.avatar" alt="" class="size-full object-cover" />
                <span v-else>{{ initials }}</span>
              </span>
              <div class="min-w-0">
                <div class="truncate text-sm font-semibold text-ink-900">{{ auth.displayName }}</div>
                <div class="mt-0.5 truncate text-xs text-ink-400">@{{ auth.user?.username }}</div>
              </div>
            </div>
          </div>
          <nav class="p-2">
            <RouterLink v-for="item in nav" :key="item.to" :to="item.to" :class="['flex h-10 items-center gap-2.5 rounded-lg px-3 text-sm transition', isActive(item) ? 'bg-brand-50 font-medium text-brand-700' : 'text-ink-600 hover:bg-ink-50 hover:text-ink-900']">
              <component :is="item.icon" :class="['size-4 shrink-0', isActive(item) ? 'text-brand-600' : 'text-ink-400']" />
              {{ item.label }}
            </RouterLink>
          </nav>
          <div class="border-t border-ink-50 p-2">
            <button class="flex h-10 w-full items-center gap-2.5 rounded-lg px-3 text-sm text-ink-500 transition hover:bg-red-50 hover:text-red-600" @click="logout">
              <LogOut class="size-4" /> 退出登录
            </button>
          </div>
        </div>
      </aside>

      <main class="min-w-0 max-w-[1080px] flex-1">
        <RouterView />
      </main>
    </div>

    <Transition enter-active-class="transition duration-200" enter-from-class="opacity-0" leave-active-class="transition duration-150" leave-to-class="opacity-0">
      <div v-if="sidebarOpen" class="fixed inset-0 z-50 bg-ink-950/40 backdrop-blur-sm lg:hidden" @click.self="sidebarOpen = false">
        <div class="h-full w-72 bg-white p-4 shadow-2xl" role="dialog" aria-modal="true" aria-label="导航菜单" tabindex="-1" @keydown.esc="sidebarOpen = false">
          <div class="flex items-center justify-between">
            <BrandMark />
            <button class="grid size-9 place-items-center rounded-lg text-ink-400 hover:bg-ink-100" @click="sidebarOpen = false"><X class="size-5" /></button>
          </div>
          <div class="mt-6 flex items-center gap-3 border-b border-ink-100 pb-4">
            <span class="grid size-10 place-items-center rounded-full bg-brand-600 text-sm font-semibold text-white">{{ initials }}</span>
            <div><div class="text-sm font-semibold">{{ auth.displayName }}</div><div class="text-xs text-ink-400">@{{ auth.user?.username }}</div></div>
          </div>
          <nav class="mt-3 space-y-1">
            <RouterLink v-for="item in nav" :key="item.to" :to="item.to" :class="['flex h-11 items-center gap-3 rounded-lg px-3 text-sm', isActive(item) ? 'bg-brand-50 font-medium text-brand-700' : 'text-ink-600']" @click="sidebarOpen = false">
              <component :is="item.icon" class="size-4" /> {{ item.label }}
            </RouterLink>
          </nav>
          <button class="mt-4 flex h-11 w-full items-center gap-3 rounded-lg px-3 text-sm text-red-600 hover:bg-red-50" @click="logout"><LogOut class="size-4" /> 退出登录</button>
        </div>
      </div>
    </Transition>
  </div>
</template>
