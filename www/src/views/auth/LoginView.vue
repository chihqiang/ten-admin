<script setup lang="ts">
/** 用户登录页。 */
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ArrowLeft, ArrowRight, Check, Eye, EyeOff, Loader2, LockKeyhole, ShieldCheck, Sparkles } from "@lucide/vue";

import BrandMark from "@/components/brand/BrandMark.vue";
import { ApiError } from "@/lib/client";
import { safeInternalPath } from "@/lib/url";
import { authApi } from "@/api/auth";
import { useAuthStore } from "@/stores/auth";
import { useSiteStore } from "@/stores/site";
import { toast } from "@/lib/toast";

const auth = useAuthStore();
const site = useSiteStore();
const router = useRouter();
const route = useRoute();

/** 登录账号。 */
const username = ref("");
/** 登录密码。 */
const password = ref("");
/** 是否显示密码明文。 */
const showPassword = ref(false);
/** 提交中状态。 */
const submitting = ref(false);
const captchaEnabled = computed(() => site.captchaEnabled);
const captcha = ref<{ captchaId: string; image: string } | null>(null);
const captchaCode = ref("");

/** 登录成功后的站内跳转地址；同时拦截 `//evil.com` 等开放重定向。 */
const redirect = computed(() => safeInternalPath(route.query.redirect, "/user"));
const registered = computed(() => route.query.registered === "1");

/** 获取登录配置和验证码。 */
async function loadCaptcha() {
  try {
    await site.load();
    if (site.captchaEnabled) captcha.value = await authApi.captcha();
  } catch (err) {
    toast.error("验证码加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  }
}

onMounted(() => {
  if (registered.value) toast.info("注册成功", "请使用新账号登录");
  void loadCaptcha();
});

/** 校验表单并登录。 */
async function submit() {
  if (!username.value.trim() || !password.value) {
    toast.error("请输入账号和密码");
    return;
  }
  if (site.captchaEnabled && (!captcha.value || !captchaCode.value.trim())) {
    toast.error("请输入验证码");
    return;
  }
  submitting.value = true;
  try {
    await auth.login(username.value.trim(), password.value, captcha.value?.captchaId, captchaCode.value.trim());
    await router.replace(redirect.value);
  } catch (err) {
    toast.error("登录失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="grid min-h-screen bg-white lg:grid-cols-[1.05fr_1fr]">
    <section class="relative hidden overflow-hidden border-r border-ink-100 bg-[#eef4ff] p-10 text-ink-900 lg:flex lg:flex-col lg:justify-between">
      <div class="light-grid absolute inset-0" />
      <div class="absolute -top-32 left-1/3 h-96 w-96 rounded-full bg-brand-400/20 blur-[100px]" />
      <div class="relative"><BrandMark /></div>
      <div class="relative max-w-md">
        <div class="badge border-ink-200 bg-white text-ink-600 shadow-sm"><Sparkles class="size-3.5 text-brand-500" /> 用户中心</div>
        <h1 class="mt-6 text-4xl leading-tight font-bold tracking-tight">登录后，继续你的工作。</h1>
        <p class="mt-4 text-sm leading-7 text-ink-500">个人资料、账户安全、收货地址和资产信息，都在同一个地方。</p>
        <div class="mt-8 space-y-3 text-sm text-ink-600">
          <div class="flex items-center gap-2"><Check class="size-4 text-brand-500" /> 独立于后台账号的用户体系</div>
          <div class="flex items-center gap-2"><Check class="size-4 text-brand-500" /> 登录态自动刷新</div>
          <div class="flex items-center gap-2"><Check class="size-4 text-brand-500" /> 个人资料与地址长期保存</div>
        </div>
      </div>
      <div class="relative text-xs text-ink-300">© {{ new Date().getFullYear() }} Ten Admin</div>
    </section>

    <section class="flex flex-col px-5 py-6 sm:px-10 lg:px-16">
      <div class="flex items-center justify-between">
        <RouterLink to="/" class="inline-flex items-center gap-2 text-sm text-ink-500 hover:text-ink-900"><ArrowLeft class="size-4" /> 返回首页</RouterLink>
        <span class="text-sm text-ink-500">还没有账号？<RouterLink to="/register" class="font-semibold text-brand-600 hover:text-brand-700">注册</RouterLink></span>
      </div>

      <div class="mx-auto flex w-full max-w-[400px] flex-1 flex-col justify-center py-12">
        <div class="mb-8">
          <div class="grid size-11 place-items-center rounded-xl bg-brand-600 text-white"><LockKeyhole class="size-5" /></div>
          <h1 class="mt-5 text-2xl font-bold tracking-tight">欢迎回来</h1>
          <p class="mt-2 text-sm text-ink-500">使用 Ten Admin 用户账号登录。</p>
        </div>

        <form class="space-y-5" @submit.prevent="submit">
          <div>
            <label class="label" for="username">账号</label>
            <input id="username" v-model="username" class="input" autocomplete="username" placeholder="用户名" autofocus />
          </div>
          <div>
            <div class="flex items-center justify-between">
              <label class="label" for="password">密码</label>
              <span class="text-xs text-ink-400">忘记密码请联系管理员</span>
            </div>
            <div class="relative">
              <input id="password" v-model="password" :type="showPassword ? 'text' : 'password'" class="input input-action" autocomplete="current-password" placeholder="请输入密码" />
              <button type="button" class="absolute top-1/2 right-2 grid size-8 -translate-y-1/2 place-items-center rounded-lg text-ink-400 hover:bg-ink-100" :aria-label="showPassword ? '隐藏密码' : '显示密码'" @click="showPassword = !showPassword">
                <EyeOff v-if="showPassword" class="size-4" />
                <Eye v-else class="size-4" />
              </button>
            </div>
          </div>

          <div v-if="captchaEnabled">
            <label class="label" for="captcha">验证码</label>
            <div class="flex items-center gap-2">
              <input id="captcha" v-model="captchaCode" class="input" autocomplete="off" placeholder="请输入验证码" />
              <button type="button" class="shrink-0 overflow-hidden rounded-lg border border-ink-100" aria-label="刷新验证码" @click="loadCaptcha">
                <img v-if="captcha" :src="captcha.image" alt="验证码" class="h-10 w-28 object-cover" />
                <span v-else class="grid h-10 w-28 place-items-center text-xs text-ink-400">加载中</span>
              </button>
            </div>
          </div>

          <button type="submit" class="btn-brand w-full py-3" :disabled="submitting">
            <Loader2 v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? "登录中..." : "登录" }}
            <ArrowRight v-if="!submitting" class="size-4" />
          </button>
        </form>

        <div class="mt-8 flex items-center gap-2 rounded-xl border border-ink-100 bg-ink-50/60 px-4 py-3 text-xs text-ink-500">
          <ShieldCheck class="size-4 text-mint-500" />
          登录信息仅用于建立用户会话，不会与后台账号混用。
        </div>
      </div>
    </section>
  </div>
</template>
