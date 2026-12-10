<script setup lang="ts">
/** 通用页面标题。 */
/** kicker 用于显示 mono 小标题。 */
defineProps<{ kicker: string; title: string; description?: string }>();
</script>

<template>
  <div class="mb-6 flex flex-wrap items-end justify-between gap-3">
    <div>
      <div class="tech-label text-brand-600">{{ kicker }}</div>
      <h1 class="mt-2 text-2xl font-semibold tracking-tight text-ink-900">{{ title }}</h1>
      <p v-if="description" class="mt-1 text-sm text-ink-500">{{ description }}</p>
    </div>
    <div v-if="$slots.default"><slot /></div>
  </div>
</template>
