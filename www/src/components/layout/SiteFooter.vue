<script setup lang="ts">
/** 官网页脚。 */
import BrandMark from "@/components/brand/BrandMark.vue";
</script>

<template>
  <footer class="border-t border-ink-100 bg-white py-12 text-ink-900">
    <div class="container-page">
      <div class="flex flex-col justify-between gap-10 md:flex-row">
        <div class="max-w-sm">
          <BrandMark />
          <p class="mt-4 text-sm leading-7 text-ink-500">
            面向长期维护的 Go 管理后台基础设施。模块化内核、RBAC、OAuth 2.0 / OIDC、Passkey 与协议化 UI，一个仓库完成从脚手架到产品。
          </p>
        </div>
        <div class="grid grid-cols-2 gap-10 text-sm sm:grid-cols-3">
          <div>
            <div class="mb-3 text-xs font-semibold tracking-widest text-ink-400 uppercase">产品</div>
            <a class="block py-1.5 text-ink-600 hover:text-brand-600" href="/#features">能力</a>
            <a class="block py-1.5 text-ink-600 hover:text-brand-600" href="/#architecture">架构</a>
            <a class="block py-1.5 text-ink-600 hover:text-brand-600" href="/#stack">技术栈</a>
          </div>
          <div>
            <div class="mb-3 text-xs font-semibold tracking-widest text-ink-400 uppercase">入口</div>
            <RouterLink class="block py-1.5 text-ink-600 hover:text-brand-600" to="/login">用户登录</RouterLink>
            <RouterLink class="block py-1.5 text-ink-600 hover:text-brand-600" to="/user">用户中心</RouterLink>
            <a class="block py-1.5 text-ink-600 hover:text-brand-600" href="https://github.com/chihqiang/ten-admin" target="_blank" rel="noreferrer">GitHub</a>
          </div>
          <div>
            <div class="mb-3 text-xs font-semibold tracking-widest text-ink-400 uppercase">状态</div>
            <span class="inline-flex items-center gap-2 py-1.5 text-ink-600"><span class="size-1.5 rounded-full bg-mint-400" /> 持续迭代中</span>
            <span class="block py-1.5 text-ink-600">Go · Vue · Next.js</span>
          </div>
        </div>
      </div>
      <div class="mt-10 flex flex-col gap-2 border-t border-ink-100 pt-6 text-xs text-ink-400 sm:flex-row sm:justify-between">
        <span>© {{ new Date().getFullYear() }} Ten Admin. Built for the long run.</span>
        <span>Go · Vue 3 · Tailwind CSS</span>
      </div>
    </div>
  </footer>
</template>
