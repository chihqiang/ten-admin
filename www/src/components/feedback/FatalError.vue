<script setup lang="ts">
/** 前端运行时错误页；用于渲染异常、chunk 加载失败等。 */
import { AlertTriangle, RotateCw } from "@lucide/vue";

defineProps<{ error?: Error | null }>();
const emit = defineEmits<{ retry: [] }>();

/** 开发环境展示错误详情，生产环境只展示概要。 */
function detail(error?: Error | null): string {
  if (!error) return "页面加载失败，请重试。";
  return import.meta.env.DEV ? error.message : "页面加载失败，请刷新后重试。";
}
</script>

<template>
  <div class="flex min-h-screen flex-col items-center justify-center bg-[#f6f9ff] px-6 text-center">
    <RouterLink to="/" class="mb-10 inline-flex items-center gap-2.5">
      <span class="grid size-10 place-items-center rounded-xl bg-gradient-to-br from-brand-500 to-brand-700 text-white shadow-lg shadow-brand-500/20">
        <svg viewBox="0 0 24 24" class="size-5" fill="none" aria-hidden="true"><path d="M5 7.5h14M5 12h9M5 16.5h6" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" /><circle cx="18" cy="16.5" r="2.2" fill="currentColor" /></svg>
      </span>
      <span class="text-sm font-bold tracking-tight text-ink-900">Ten Admin</span>
    </RouterLink>

    <div class="grid size-14 place-items-center rounded-2xl bg-red-50 text-red-500"><AlertTriangle class="size-6" /></div>
    <div class="tech-label mt-6 text-red-400">/ system error /</div>
    <h1 class="mt-3 text-2xl font-semibold tracking-tight">页面出了点问题</h1>
    <p class="mt-2 max-w-md text-sm leading-7 text-ink-500">{{ detail(error) }}</p>

    <div class="mt-7 flex gap-2">
      <button type="button" class="btn-brand" @click="emit('retry')"><RotateCw class="size-4" /> 重新加载</button>
      <RouterLink to="/" class="btn-outline">返回首页</RouterLink>
    </div>
  </div>
</template>
