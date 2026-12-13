<script setup lang="ts">
/** 资产流水：余额和积分的分页变动记录。 */
import { computed, onMounted, ref } from "vue";
import { ChevronLeft, ChevronRight, Coins, Loader2, ReceiptText, Wallet } from "@lucide/vue";

import ErrorBanner from "@/components/ui/ErrorBanner.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { AssetType, assetApi } from "@/api/assets";
import { ApiError } from "@/lib/client";
import { dateTime, money } from "@/lib/format";
import { toast } from "@/lib/toast";
import type { AssetLog } from "@/api/assets";

const filters = [
  { value: 0, label: "全部" },
  { value: AssetType.Balance, label: "余额" },
  { value: AssetType.Points, label: "积分" },
];

const filter = ref<number>(0);
const page = ref(1);
const size = 10;
const total = ref(0);
const logs = ref<AssetLog[]>([]);
const loading = ref(true);
const error = ref("");
const pages = computed(() => Math.max(1, Math.ceil(total.value / size)));

/** 加载当前筛选条件下的流水。 */
async function load() {
  loading.value = true;
  error.value = "";
  try {
    const result = await assetApi.list(page.value, size, filter.value === 0 ? undefined : (filter.value as AssetType));
    logs.value = result.list;
    total.value = result.total;
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "流水加载失败，请重试";
    toast.error("流水加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    loading.value = false;
  }
}

/** 切换资产类型。 */
async function changeFilter(value: number) {
  filter.value = value;
  page.value = 1;
  await load();
}

/** 翻页。 */
async function goPage(next: number) {
  if (next < 1 || next > pages.value || next === page.value) return;
  page.value = next;
  await load();
}

/** 资产变动展示；余额单位为分，积分单位为个。 */
function amount(log: AssetLog) {
  const prefix = log.changeAmount > 0 ? "+" : "-";
  const value = Math.abs(log.changeAmount);
  return `${prefix}${log.assetType === AssetType.Balance ? money(value) : `${value} 积分`}`;
}

onMounted(load);
</script>

<template>
  <div class="space-y-5">
    <PageHeader kicker="/ assets /" title="资产流水" description="查看余额和积分的每一次变动记录。" />

    <ErrorBanner v-if="error" :message="error" @retry="load" />

    <section class="card p-4">
      <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="item in filters"
            :key="item.value"
            :class="['rounded-lg px-3 py-1.5 text-xs font-medium transition', filter === item.value ? 'bg-brand-600 text-white' : 'bg-ink-50 text-ink-500 hover:bg-ink-100']"
            @click="changeFilter(item.value)"
          >
            {{ item.label }}
          </button>
        </div>
        <span class="font-mono text-[10px] text-ink-400">TOTAL / {{ total }}</span>
      </div>
    </section>

    <section class="card overflow-hidden">
      <div v-if="loading" class="divide-y divide-ink-50">
        <div v-for="index in 6" :key="index" class="flex items-center gap-3 p-4">
          <div class="size-9 animate-pulse rounded-lg bg-ink-50" />
          <div class="flex-1 space-y-2"><div class="h-3 w-28 animate-pulse rounded bg-ink-50" /><div class="h-2.5 w-40 animate-pulse rounded bg-ink-50" /></div>
          <div class="h-4 w-16 animate-pulse rounded bg-ink-50" />
        </div>
      </div>

      <div v-else-if="logs.length === 0" class="flex flex-col items-center justify-center px-4 py-16 text-center">
        <div class="grid size-11 place-items-center rounded-full bg-brand-50 text-brand-500"><ReceiptText class="size-5" /></div>
        <div class="mt-3 text-sm font-medium">暂无资产流水</div>
        <p class="mt-1 text-xs text-ink-400">消费、退款、签到和后台调账都会记录在这里。</p>
      </div>

      <div v-else class="divide-y divide-ink-50">
        <div v-for="log in logs" :key="log.id" class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
          <div :class="['grid size-9 shrink-0 place-items-center rounded-lg', log.assetType === AssetType.Balance ? 'bg-brand-50 text-brand-600' : 'bg-amber-50 text-amber-500']">
            <Wallet v-if="log.assetType === AssetType.Balance" class="size-4" />
            <Coins v-else class="size-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm font-medium text-ink-800">{{ log.reason || "资产变动" }}</span>
              <span class="rounded bg-ink-50 px-1.5 py-0.5 font-mono text-[10px] text-ink-400">{{ log.assetType === AssetType.Balance ? "余额" : "积分" }}</span>
            </div>
            <div class="mt-1 text-[11px] text-ink-400">
              {{ dateTime(log.createdAt) }} ·
              {{ log.assetType === AssetType.Balance ? money(log.beforeAmount) : log.beforeAmount }}
              →
              {{ log.assetType === AssetType.Balance ? money(log.afterAmount) : log.afterAmount }}
              <span v-if="log.bizType"> · {{ log.bizType }}</span>
            </div>
          </div>
          <div :class="['shrink-0 text-left text-sm font-semibold sm:text-right', log.changeAmount > 0 ? 'text-mint-600' : 'text-red-500']">
            {{ amount(log) }}
          </div>
        </div>
      </div>
    </section>

    <div v-if="!loading && total > size" class="flex items-center justify-center gap-2 text-xs text-ink-500">
      <button class="grid size-8 place-items-center rounded-lg border border-ink-100 bg-white disabled:opacity-40" :disabled="page <= 1" aria-label="上一页" @click="goPage(page - 1)"><ChevronLeft class="size-4" /></button>
      <span class="font-mono">{{ page }} / {{ pages }}</span>
      <button class="grid size-8 place-items-center rounded-lg border border-ink-100 bg-white disabled:opacity-40" :disabled="page >= pages" aria-label="下一页" @click="goPage(page + 1)"><ChevronRight class="size-4" /></button>
    </div>
  </div>
</template>
