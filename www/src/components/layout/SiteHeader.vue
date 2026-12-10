<script setup lang="ts">
/** 官网顶部导航。 */
import { ref } from "vue";
import { useRouter } from "vue-router";
import { ArrowUpRight, Menu, X } from "@lucide/vue";

import BrandMark from "@/components/brand/BrandMark.vue";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const router = useRouter();
const open = ref(false);

const links = [
  { label: "能力", href: "/#features" },
  { label: "架构", href: "/#architecture" },
  { label: "技术栈", href: "/#stack" },
];

/** 根据登录态进入用户中心或登录页。 */
function goUser() {
  open.value = false;
  void router.push(auth.isAuthenticated ? "/user" : "/login");
}
</script>

<template>
  <header class="fixed inset-x-0 top-0 z-50 border-b border-ink-100/80 bg-white/85 backdrop-blur-xl">
    <div class="container-page flex h-16 items-center justify-between">
      <BrandMark />

      <nav class="hidden items-center gap-8 md:flex">
        <a v-for="link in links" :key="link.href" :href="link.href" class="text-sm font-medium text-ink-500 transition hover:text-ink-900">
          {{ link.label }}
        </a>
      </nav>

      <div class="hidden items-center gap-2 md:flex">
        <button class="btn-ghost text-ink-600 hover:bg-ink-100 hover:text-ink-900" @click="goUser">
          {{ auth.isAuthenticated ? "用户中心" : "登录" }}
        </button>
        <a href="https://github.com/chihqiang/ten-admin" target="_blank" rel="noreferrer" class="btn bg-brand-600 px-4 py-2.5 text-white hover:bg-brand-500">
          <span>GitHub</span>
          <ArrowUpRight class="size-3.5" />
        </a>
      </div>

      <button class="grid size-10 place-items-center rounded-xl text-ink-600 hover:bg-ink-100 md:hidden" aria-label="打开菜单" @click="open = !open">
        <X v-if="open" class="size-5" />
        <Menu v-else class="size-5" />
      </button>
    </div>

    <div v-if="open" class="border-t border-ink-100 bg-white px-5 py-4 md:hidden">
      <a v-for="link in links" :key="link.href" :href="link.href" class="block rounded-lg px-3 py-3 text-sm text-ink-600 hover:bg-ink-50" @click="open = false">
        {{ link.label }}
      </a>
      <button class="mt-2 w-full rounded-lg bg-brand-600 px-3 py-3 text-sm font-semibold text-white hover:bg-brand-500" @click="goUser">
        {{ auth.isAuthenticated ? "进入用户中心" : "登录" }}
      </button>
    </div>
  </header>
</template>
