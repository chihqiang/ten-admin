<script setup lang="ts">
/** 页面级加载错误提示，带重试入口。 */
import { AlertCircle } from "@lucide/vue";

defineProps<{ message: string }>();
const emit = defineEmits<{ retry: [] }>();
</script>

<template>
  <div class="flex items-center justify-between gap-3 rounded-lg border border-red-100 bg-red-50 px-3 py-2 text-xs text-red-600">
    <span class="flex min-w-0 items-center gap-2">
      <AlertCircle class="size-4 shrink-0" />
      <span class="truncate">{{ message }}</span>
    </span>
    <button type="button" class="shrink-0 underline" @click="emit('retry')">重试</button>
  </div>
</template>
