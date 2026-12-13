<script setup lang="ts">
/** 全局 Toast 浮层，不占用页面内容布局。 */
import { AlertCircle, CheckCircle2, Info, X } from "@lucide/vue";

import { dismissToast, toasts } from "@/lib/toast";

const styles = {
  success: { icon: CheckCircle2, iconClass: "bg-mint-500/10 text-mint-500" },
  error: { icon: AlertCircle, iconClass: "bg-red-50 text-red-500" },
  info: { icon: Info, iconClass: "bg-brand-50 text-brand-600" },
} as const;
</script>

<template>
  <Teleport to="body">
    <div class="pointer-events-none fixed inset-x-4 top-4 z-[200] flex flex-col items-end gap-2 sm:inset-x-auto sm:right-5 sm:top-5 sm:w-[360px]" role="region" aria-label="通知" aria-live="polite" aria-atomic="false">
      <TransitionGroup
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="translate-x-2 opacity-0"
        enter-to-class="translate-x-0 opacity-100"
        leave-active-class="transition duration-150 ease-in"
        leave-from-class="translate-x-0 opacity-100"
        leave-to-class="translate-x-2 opacity-0"
      >
        <div v-for="item in toasts" :key="item.id" class="card pointer-events-auto flex w-full items-start gap-3 border-ink-100 p-3.5 shadow-lg shadow-ink-950/10">
          <span :class="['grid size-8 shrink-0 place-items-center rounded-lg', styles[item.kind].iconClass]">
            <component :is="styles[item.kind].icon" class="size-4" />
          </span>
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium text-ink-900">{{ item.title }}</div>
            <p v-if="item.description" class="mt-0.5 break-words text-xs leading-5 text-ink-500">{{ item.description }}</p>
          </div>
          <button type="button" class="grid size-7 shrink-0 place-items-center rounded-md text-ink-300 hover:bg-ink-100 hover:text-ink-700" aria-label="关闭通知" @click="dismissToast(item.id)">
            <X class="size-3.5" />
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>
