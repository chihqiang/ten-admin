<script setup lang="ts">
/** 公开支付页：无需登录查看支付摘要；余额支付需要登录。 */
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { AlertCircle, ArrowLeft, Ban, Check, CheckCircle2, Clock3, Loader2, LockKeyhole, RotateCcw, ShieldCheck, Wallet } from "@lucide/vue";

import BrandMark from "@/components/brand/BrandMark.vue";
import { paymentApi } from "@/api/payment";
import type { PublicPayment } from "@/api/payment";
import { ApiError } from "@/lib/client";
import { dateTime, money } from "@/lib/format";
import { toast } from "@/lib/toast";
import { useAuthStore } from "@/stores/auth";

const route = useRoute();
const router = useRouter();
const token = String(route.params.token ?? "");
const auth = useAuthStore();
const data = ref<PublicPayment | null>(null);
const loading = ref(true);
const paying = ref(false);
const error = ref("");
const now = ref(Date.now());
let timer: number | undefined;

/** 支付截止时间，单位为毫秒。 */
const deadline = computed(() => data.value?.expiresAt ? new Date(data.value.expiresAt).getTime() : 0);
/** 剩余毫秒数。 */
const remaining = computed(() => Math.max(0, deadline.value - now.value));
/** 是否存在支付截止时间。 */
const hasDeadline = computed(() => deadline.value > 0);
/** 倒计时文案。 */
const countdown = computed(() => {
  const total = Math.floor(remaining.value / 1000);
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = total % 60;
  const pad = (value: number) => String(value).padStart(2, "0");
  return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`;
});
const deadlineText = computed(() => data.value?.expiresAt ? `有效期至 ${dateTime(data.value.expiresAt)}` : "");
/** 只有待支付、支付中的支付单可以继续支付；倒计时结束后立即视为过期。 */
const payable = computed(() => (data.value?.status === "pending" || data.value?.status === "paying") && (!hasDeadline.value || remaining.value > 0));
const paid = computed(() => data.value?.status === "paid");
/** 支付完成后的安全返回地址。 */
const returnTo = computed(() => {
  const target = data.value?.returnUrl;
  return target && target.startsWith("/") ? target : "/user";
});

/** 加载公开支付摘要。 */
async function load() {
  loading.value = true;
  error.value = "";
  try {
    data.value = await paymentApi.summary(token);
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "支付信息加载失败";
  } finally {
    loading.value = false;
  }
}

/** 未登录时回到当前公开支付页；登录后由页面直接发起余额支付。 */
function loginToPay() {
  void router.push({ name: "login", query: { redirect: `/pay/${encodeURIComponent(token)}` } });
}

/** 已登录用户使用余额支付。 */
async function payBalance() {
  if (!data.value) return;
  paying.value = true;
  try {
    await paymentApi.payBalance(token);
    toast.success("支付成功");
    await router.replace(data.value.returnUrl || "/user");
  } catch (err) {
    toast.error("支付失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    paying.value = false;
  }
}

/** 每秒刷新倒计时，到期后切换为过期状态。 */
function tick() {
  now.value = Date.now();
  if (data.value && (data.value.status === "pending" || data.value.status === "paying") &&
    hasDeadline.value && remaining.value <= 0) {
    data.value.status = "expired";
  }
}

onMounted(async () => {
  auth.hydrate();
  await load();
  tick();
  timer = window.setInterval(tick, 1000);
});

onUnmounted(() => {
  if (timer) window.clearInterval(timer);
});
</script>

<template>
  <div class="min-h-screen bg-[#f6f9ff] px-5 py-8 sm:py-12">
    <div class="mx-auto max-w-lg">
      <div class="flex items-center justify-between">
        <BrandMark />
        <RouterLink to="/" class="inline-flex items-center gap-1.5 text-sm text-ink-500 hover:text-ink-900"><ArrowLeft class="size-4" /> 首页</RouterLink>
      </div>

      <div v-if="loading" class="card mt-10 flex items-center justify-center py-20 text-sm text-ink-400"><Loader2 class="mr-2 size-4 animate-spin" /> 加载支付信息...</div>
      <div v-else-if="error || !data" class="card mt-10 flex flex-col items-center px-6 py-16 text-center">
        <div class="grid size-12 place-items-center rounded-full bg-red-50 text-red-500"><AlertCircle class="size-5" /></div>
        <h1 class="mt-4 text-lg font-semibold">支付链接不可用</h1>
        <p class="mt-2 text-sm text-ink-400">{{ error || "支付链接已失效" }}</p>
        <RouterLink to="/" class="btn-outline mt-6">返回首页</RouterLink>
      </div>

      <div v-else class="card mt-10 overflow-hidden">
        <div class="relative border-b border-ink-100 bg-gradient-to-br from-white via-[#f3f7ff] to-[#e8f0ff] p-6">
          <div class="light-grid absolute inset-0" />
          <div class="relative">
            <div class="tech-label text-brand-600">/ secure checkout /</div>
            <div class="mt-2 flex flex-wrap items-center gap-2"><h1 class="text-xl font-semibold">{{ data.bizTitle || data.subject || "支付订单" }}</h1><span :class="['rounded-full px-2.5 py-1 text-xs font-medium', paid ? 'bg-mint-500/10 text-mint-600' : payable ? 'bg-brand-50 text-brand-700' : 'bg-ink-100 text-ink-500']">{{ paid ? "已支付" : data.status === "expired" ? "已过期" : data.status === "closed" ? "已关闭" : data.status === "refunded" || data.status === "partially_refunded" ? "已退款" : "待支付" }}</span></div>
            <p class="mt-1 font-mono text-xs text-ink-400">{{ data.intentNo }}</p>
            <div class="mt-6 flex items-end gap-2"><span class="text-3xl font-bold text-ink-900">{{ money(data.amount) }}</span><span class="pb-1 text-sm text-ink-400">应付金额</span></div>
            <div v-if="hasDeadline && payable" class="mt-4 inline-flex flex-wrap items-center gap-2 rounded-full bg-amber-50 px-3 py-1.5 text-xs text-amber-700">
              <Clock3 class="size-3.5" />
              <span>支付剩余</span>
              <span class="font-mono text-sm font-semibold tabular-nums">{{ countdown }}</span>
              <span class="text-amber-600/70">{{ deadlineText }}</span>
            </div>
          </div>
        </div>

        <div class="p-6">
          <!-- 支付成功 -->
          <div v-if="paid" class="flex flex-col items-center py-2 text-center">
            <div class="grid size-12 place-items-center rounded-full bg-mint-500/10 text-mint-500"><CheckCircle2 class="size-6" /></div>
            <h2 class="mt-4 text-lg font-semibold">支付成功</h2>
            <p class="mt-1 text-sm text-ink-400">{{ data.paidAt ? dateTime(data.paidAt) : "订单已完成支付" }}</p>
            <RouterLink :to="returnTo" class="btn-brand mt-6 w-full py-3">查看订单</RouterLink>
          </div>

          <!-- 已关闭/已过期 -->
          <div v-else-if="!payable" class="flex flex-col items-center py-2 text-center">
            <div :class="['grid size-12 place-items-center rounded-full', data.status === 'refunded' || data.status === 'partially_refunded' ? 'bg-red-50 text-red-500' : 'bg-ink-100 text-ink-400']">
              <RotateCcw v-if="data.status === 'refunded' || data.status === 'partially_refunded'" class="size-5" />
              <Ban v-else-if="data.status === 'closed'" class="size-5" />
              <Clock3 v-else class="size-5" />
            </div>
            <h2 class="mt-4 text-lg font-semibold">{{ data.status === "expired" ? "支付已过期" : data.status === "refunded" || data.status === "partially_refunded" ? "支付已退款" : "支付已关闭" }}</h2>
            <p class="mt-1 text-sm text-ink-400">
              <template v-if="data.status === 'expired'">支付链接已过期，请返回订单重新发起支付。</template>
              <template v-else-if="data.status === 'closed'">该支付单已关闭，无法继续支付。</template>
              <template v-else>已退款 {{ money(data.refundedAmount) }}。</template>
            </p>
            <RouterLink :to="returnTo" class="btn-outline mt-6 w-full py-3">返回订单</RouterLink>
          </div>

          <!-- 待支付 -->
          <template v-else>
            <div class="flex items-center gap-2 text-sm font-semibold"><Wallet class="size-4 text-brand-600" /> 余额支付</div>
            <p class="mt-2 text-sm leading-6 text-ink-500">{{ auth.isAuthenticated ? "将使用当前登录账户的余额完成支付。" : "为了保护账户资金安全，余额支付需要登录后完成。" }}</p>
            <button v-if="auth.isAuthenticated" class="btn-brand mt-5 w-full py-3" :disabled="paying" @click="payBalance">
              <Loader2 v-if="paying" class="size-4 animate-spin" /><Check v-else class="size-4" /> {{ paying ? "支付中..." : `确认支付 ${money(data.amount)}` }}
            </button>
            <button v-else class="btn-brand mt-5 w-full py-3" @click="loginToPay"><LockKeyhole class="size-4" /> 登录后支付</button>
            <div class="mt-4 flex items-center justify-center gap-1.5 text-[11px] text-ink-400"><ShieldCheck class="size-3.5 text-mint-500" /> 支付信息已加密，链接仅用于本次支付</div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
