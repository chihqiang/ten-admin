<script setup lang="ts">
/** 每日签到：状态、连续天数和当月记录。 */
import { computed, onMounted, ref } from "vue";
import { CalendarCheck, Check, ChevronLeft, ChevronRight, Flame, Loader2, Sparkles, Trophy } from "@lucide/vue";

import ErrorBanner from "@/components/ui/ErrorBanner.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { checkinApi } from "@/api/checkin";
import { ApiError } from "@/lib/client";
import { toast } from "@/lib/toast";
import type { CheckinRecord, CheckinStatus } from "@/api/checkin";

const status = ref<CheckinStatus | null>(null);
const records = ref<CheckinRecord[]>([]);
const month = ref(currentMonth());
const loading = ref(true);
const submitting = ref(false);
const error = ref("");

const monthLabel = computed(() => {
  const [year, value] = month.value.split("-");
  return `${year} 年 ${Number(value)} 月`;
});

const checkedDates = computed(() => new Set(records.value.map((record) => record.checkinDate)));
const weekLabels = ["一", "二", "三", "四", "五", "六", "日"];
const calendarCells = computed(() => {
  const [yearPart, valuePart] = month.value.split("-").map(Number);
  const year = yearPart ?? new Date().getFullYear();
  const value = valuePart ?? 1;
  const first = new Date(year, value - 1, 1);
  const start = (first.getDay() + 6) % 7;
  const days = new Date(year, value, 0).getDate();
  const cells: Array<{ day: number; date: string } | null> = Array.from({ length: start }, () => null);
  for (let day = 1; day <= days; day++) {
    cells.push({ day, date: `${month.value}-${String(day).padStart(2, "0")}` });
  }
  return cells;
});

/** 本地月份，避免 toISOString 的时区偏移。 */
function currentMonth() {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
}

/** 加载签到状态和当前月份记录。 */
async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [nextStatus, nextRecords] = await Promise.all([
      checkinApi.status(),
      checkinApi.records(month.value),
    ]);
    status.value = nextStatus;
    records.value = nextRecords.list;
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "签到信息加载失败，请重试";
    toast.error("签到信息加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    loading.value = false;
  }
}

/** 执行签到。 */
async function checkIn() {
  if (submitting.value || status.value?.checkedInToday) return;
  submitting.value = true;
  try {
    await checkinApi.checkIn();
    toast.success("签到成功", "今日签到已记录");
    await load();
  } catch (error) {
    toast.error("签到失败", error instanceof ApiError ? error.message : "请稍后重试");
  } finally {
    submitting.value = false;
  }
}

/** 切换月份并加载记录。 */
async function shiftMonth(delta: number) {
  const parts = month.value.split("-");
  const year = Number(parts[0]);
  const value = Number(parts[1] ?? 1);
  const date = new Date(year, value - 1 + delta, 1);
  month.value = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
  await load();
}

onMounted(load);
</script>

<template>
  <div class="space-y-5">
    <PageHeader kicker="/ check-in /" title="每日签到" description="每天签到积累积分，连续签到保持连续天数。" />

    <ErrorBanner v-if="error" :message="error" @retry="load" />

    <section class="relative overflow-hidden rounded-2xl border border-ink-100 bg-gradient-to-br from-white via-[#f4f8ff] to-[#e9f1ff] p-5 sm:p-6">
      <div class="light-grid absolute inset-0" />
      <div class="absolute -top-20 right-[8%] size-48 rounded-full bg-brand-400/15 blur-[60px]" />
      <div class="relative flex flex-col justify-between gap-5 sm:flex-row sm:items-center">
        <div class="flex items-center gap-4">
          <div class="grid size-12 place-items-center rounded-2xl bg-brand-600 text-white shadow-lg shadow-brand-500/20"><CalendarCheck class="size-5" /></div>
          <div>
            <div class="tech-label text-brand-600">/ daily check-in /</div>
            <div class="mt-1 text-xl font-semibold">{{ status?.checkedInToday ? "今天已签到" : "今天还没有签到" }}</div>
            <p class="mt-1 text-xs text-ink-500">{{ status?.checkedInToday ? `已连续签到 ${status.currentStreak} 天` : "签到后获得积分，明天继续。" }}</p>
          </div>
        </div>
        <button class="btn-brand px-5 py-2.5" :disabled="submitting || !status || status.checkedInToday" @click="checkIn">
          <Loader2 v-if="submitting" class="size-4 animate-spin" />
          <Check v-else-if="status?.checkedInToday" class="size-4" />
          <Sparkles v-else class="size-4" />
          {{ status?.checkedInToday ? "已签到" : submitting ? "签到中..." : "立即签到" }}
        </button>
      </div>
    </section>

    <section class="grid grid-cols-3 gap-3">
      <div class="card p-4"><div class="flex items-center justify-between"><span class="tech-label text-ink-300">streak</span><Flame class="size-4 text-amber-500" /></div><div class="mt-2 text-xl font-semibold">{{ status?.currentStreak ?? 0 }}</div><div class="text-[11px] text-ink-400">当前连续天数</div></div>
      <div class="card p-4"><div class="flex items-center justify-between"><span class="tech-label text-ink-300">total</span><CalendarCheck class="size-4 text-brand-500" /></div><div class="mt-2 text-xl font-semibold">{{ status?.totalDays ?? 0 }}</div><div class="text-[11px] text-ink-400">累计签到天数</div></div>
      <div class="card p-4"><div class="flex items-center justify-between"><span class="tech-label text-ink-300">max</span><Trophy class="size-4 text-violet-500" /></div><div class="mt-2 text-xl font-semibold">{{ status?.maxStreak ?? 0 }}</div><div class="text-[11px] text-ink-400">最长连续天数</div></div>
    </section>

    <section class="card p-5">
      <div class="flex items-center justify-between">
        <div><div class="tech-label text-brand-600">/ records /</div><h2 class="mt-1 text-base font-semibold">签到记录</h2></div>
        <div class="flex items-center gap-1.5 text-xs text-ink-500">
          <button class="grid size-7 place-items-center rounded-lg hover:bg-ink-50" aria-label="上个月" @click="shiftMonth(-1)"><ChevronLeft class="size-4" /></button>
          <span class="min-w-20 text-center">{{ monthLabel }}</span>
          <button class="grid size-7 place-items-center rounded-lg hover:bg-ink-50" aria-label="下个月" @click="shiftMonth(1)"><ChevronRight class="size-4" /></button>
        </div>
      </div>
      <div v-if="loading" class="mt-4 flex items-center gap-2 text-xs text-ink-400"><Loader2 class="size-4 animate-spin" /> 加载中</div>
      <div v-else class="mt-4">
        <div class="grid grid-cols-7 gap-1.5 text-center text-[11px] text-ink-400">
          <div v-for="label in weekLabels" :key="label" class="py-1">{{ label }}</div>
        </div>
        <div class="mt-1 grid grid-cols-7 gap-1.5">
          <div v-for="(cell, index) in calendarCells" :key="index">
            <div
              v-if="cell"
              :class="[
                'flex aspect-square flex-col items-center justify-center rounded-xl border text-xs transition',
                checkedDates.has(cell.date)
                  ? 'border-mint-200 bg-mint-500/10 font-semibold text-mint-600'
                  : 'border-transparent text-ink-400 hover:bg-ink-50',
              ]"
            >
              <span>{{ cell.day }}</span>
              <span v-if="checkedDates.has(cell.date)" class="mt-0.5 size-1.5 rounded-full bg-mint-500" />
            </div>
          </div>
        </div>
        <div class="mt-4 flex items-center justify-between text-[11px] text-ink-400">
          <span>本月已签到 {{ records.length }} 天</span>
          <span class="inline-flex items-center gap-1"><span class="size-2 rounded-full bg-mint-500" /> 已签到</span>
        </div>
      </div>
    </section>
  </div>
</template>
