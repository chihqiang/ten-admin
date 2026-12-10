<script setup lang="ts">
/** 404 页面：保留站点导航，提供返回入口。 */
import { ArrowLeft, Compass } from "@lucide/vue";

import SiteFooter from "@/components/layout/SiteFooter.vue";
import SiteHeader from "@/components/layout/SiteHeader.vue";
</script>

<template>
  <div class="min-h-screen bg-[#f6f9ff]">
    <SiteHeader />
    <main class="flex min-h-[calc(100vh-4rem)] flex-col items-center justify-center px-6 pt-16 text-center">
      <div class="tech-label text-brand-500">/ route not found /</div>
      <div class="mt-5 text-7xl font-bold tracking-[-0.06em] text-ink-200 sm:text-8xl">404</div>
      <div class="mt-4 grid size-12 place-items-center rounded-2xl bg-white text-brand-500 shadow-sm"><Compass class="size-5" /></div>
      <h1 class="mt-4 text-2xl font-semibold tracking-tight">页面不存在</h1>
      <p class="mt-2 max-w-sm text-sm leading-7 text-ink-500">你访问的页面可能已被移动、删除，或者链接地址有误。</p>
      <div class="mt-7 flex gap-2">
        <RouterLink to="/" class="btn-brand"><ArrowLeft class="size-4" /> 返回首页</RouterLink>
        <RouterLink to="/login" class="btn-outline">用户登录</RouterLink>
      </div>
    </main>
    <SiteFooter />
  </div>
</template>
