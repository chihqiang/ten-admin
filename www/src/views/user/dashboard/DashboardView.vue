<script setup lang="ts">
/** 个人中心概览：资料、资产和快捷入口。 */
import { computed, onMounted, ref } from "vue";
import { ArrowUpRight, CalendarCheck, Coins, MapPin, Sparkles, UserRound, Wallet } from "@lucide/vue";

import ErrorBanner from "@/components/ui/ErrorBanner.vue";
import { addressApi } from "@/api/addresses";
import { useAuthStore } from "@/stores/auth";
import { money } from "@/lib/format";

const auth = useAuthStore();
const addressCount = ref(0);
const loading = ref(true);
const error = ref("");

const user = computed(() => auth.user);
const profileCompletion = computed(() => {
  const value = user.value;
  if (!value) return 0;
  return Math.round(([value.nickname, value.avatar, value.phone, value.email].filter(Boolean).length / 4) * 100);
});

/** 加载概览数据；任一请求失败时展示错误提示而不是静默显示 0。 */
async function load() {
  loading.value = true;
  error.value = "";
  const results = await Promise.allSettled([
    auth.refreshProfile(),
    addressApi.list().then((list) => { addressCount.value = list.length; }),
  ]);
  if (results.some((item) => item.status === "rejected")) {
    error.value = "部分数据加载失败，请重试";
  }
  loading.value = false;
}

onMounted(load);
</script>

<template>
  <div class="space-y-5">
    <ErrorBanner v-if="error" :message="error" @retry="load" />
    <section class="relative overflow-hidden rounded-2xl border border-ink-100 bg-gradient-to-br from-white via-[#f3f7ff] to-[#e8f0ff] p-5 sm:p-6">
      <div class="light-grid absolute inset-0" />
      <div class="absolute -top-24 right-[8%] size-56 rounded-full bg-brand-400/15 blur-[70px]" />
      <div class="relative flex flex-col justify-between gap-5 sm:flex-row sm:items-center">
        <div class="flex items-center gap-4">
          <div class="grid size-14 shrink-0 place-items-center overflow-hidden rounded-2xl bg-gradient-to-br from-brand-500 to-brand-700 text-lg font-semibold text-white shadow-lg shadow-brand-500/20">
            <img v-if="user?.avatar" :src="user.avatar" alt="" class="size-full object-cover" />
            <span v-else>{{ auth.displayName.slice(0, 1).toUpperCase() }}</span>
          </div>
          <div>
            <div class="tech-label text-brand-600">/ user workspace /</div>
            <h1 class="mt-1.5 text-xl font-semibold tracking-tight text-ink-900 sm:text-2xl">你好，{{ user?.nickname || user?.username }}</h1>
            <p class="mt-1 text-sm text-ink-500">今天是 {{ new Date().toLocaleDateString("zh-CN", { year: "numeric", month: "long", day: "numeric" }) }}，欢迎回来。</p>
          </div>
        </div>
        <RouterLink to="/user/profile" class="btn-outline px-3.5 py-2 text-xs">账户安全 <ArrowUpRight class="size-3.5" /></RouterLink>
      </div>
    </section>

    <section class="grid grid-cols-3 gap-3">
      <div class="card tech-corners p-4">
        <div class="flex items-center justify-between"><span class="tech-label text-ink-300">balance</span><Wallet class="size-4 text-brand-500" /></div>
        <div class="mt-3 text-xl font-semibold tracking-tight">{{ user ? money(user.balance) : "-" }}</div>
        <div class="mt-1 text-[11px] text-ink-400">账户余额</div>
      </div>
      <div class="card tech-corners p-4">
        <div class="flex items-center justify-between"><span class="tech-label text-ink-300">points</span><Coins class="size-4 text-brand-500" /></div>
        <div class="mt-3 text-xl font-semibold tracking-tight">{{ user?.points ?? "-" }}</div>
        <div class="mt-1 text-[11px] text-ink-400">账户积分</div>
      </div>
      <div class="card tech-corners p-4">
        <div class="flex items-center justify-between"><span class="tech-label text-ink-300">addresses</span><MapPin class="size-4 text-brand-500" /></div>
        <div class="mt-3 text-xl font-semibold tracking-tight">{{ loading ? "-" : addressCount }}</div>
        <div class="mt-1 text-[11px] text-ink-400">收货地址</div>
      </div>
    </section>

    <div class="grid gap-4 lg:grid-cols-2">
      <section class="card tech-corners p-5">
        <div class="tech-label text-brand-600">/ check-in /</div>
        <h2 class="mt-1 text-base font-semibold">每日签到</h2>
        <p class="mt-2 text-sm leading-6 text-ink-500">每天签到积累积分，连续签到保持连续天数。</p>
        <RouterLink to="/user/checkin" class="btn-brand mt-4 inline-flex items-center gap-1.5 px-4 py-2 text-xs">
          <CalendarCheck class="size-4" /> 去签到
        </RouterLink>
      </section>

      <section class="card tech-corners p-5">
        <div class="flex items-center justify-between">
          <div class="tech-label text-brand-600">/ profile /</div>
          <span class="font-mono text-[10px] text-ink-300">{{ profileCompletion }}%</span>
        </div>
        <h2 class="mt-1 text-base font-semibold">资料完整度</h2>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-ink-100"><div class="h-full rounded-full bg-brand-500 transition-all" :style="{ width: `${profileCompletion}%` }" /></div>
        <p class="mt-3 text-xs leading-6 text-ink-500">完善头像、昵称、手机号和邮箱，可以获得更完整的账户体验。</p>
        <div class="mt-3 flex gap-3 text-xs">
          <RouterLink to="/user/profile" class="inline-flex items-center gap-1 text-brand-600"><UserRound class="size-3.5" /> 账户安全</RouterLink>
          <RouterLink to="/user/assets" class="inline-flex items-center gap-1 text-brand-600"><Sparkles class="size-3.5" /> 资产流水</RouterLink>
        </div>
      </section>
    </div>
  </div>
</template>
