<script setup lang="ts">
/** 用户注册页。 */
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { ArrowLeft, ArrowRight, Loader2, UserPlus } from "@lucide/vue";

import BrandMark from "@/components/brand/BrandMark.vue";
import { authApi } from "@/api/auth";
import { ApiError } from "@/lib/client";
import { toast } from "@/lib/toast";
import { useSiteStore } from "@/stores/site";

const router = useRouter();
const site = useSiteStore();

/** 注册表单。 */
const form = ref({ username: "", password: "", nickname: "", email: "", phone: "" });
/** 提交中状态。 */
const submitting = ref(false);
const captchaEnabled = computed(() => site.captchaEnabled);
const captcha = ref<{ captchaId: string; image: string } | null>(null);
const captchaCode = ref("");

/** 获取注册验证码。 */
async function loadCaptcha() {
  try {
    await site.load();
    if (site.captchaEnabled) captcha.value = await authApi.captcha();
  } catch (err) {
    toast.error("验证码加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  }
}

onMounted(loadCaptcha);

/** 校验表单并注册账号。 */
async function submit() {
  if (!form.value.username.trim() || !form.value.password) {
    toast.error("请输入账号和密码");
    return;
  }
  if (form.value.password.length < 8) {
    toast.error("密码至少 8 位");
    return;
  }
  if (site.captchaEnabled && (!captcha.value || !captchaCode.value.trim())) {
    toast.error("请输入验证码");
    return;
  }
  submitting.value = true;
  try {
    await authApi.register({
      username: form.value.username.trim(),
      password: form.value.password,
      nickname: form.value.nickname.trim(),
      email: form.value.email.trim(),
      phone: form.value.phone.trim(),
      captchaId: captcha.value?.captchaId,
      captchaCode: captchaCode.value.trim(),
    });
    await router.replace({ name: "login", query: { registered: "1" } });
  } catch (err) {
    toast.error("注册失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="min-h-screen bg-ink-50/60">
    <div class="container-page flex min-h-screen flex-col py-6">
      <div class="flex items-center justify-between">
        <BrandMark />
        <RouterLink to="/login" class="inline-flex items-center gap-2 text-sm text-ink-500 hover:text-ink-900"><ArrowLeft class="size-4" /> 返回登录</RouterLink>
      </div>

      <div class="mx-auto flex w-full max-w-lg flex-1 items-center py-10">
        <div class="card w-full p-6 sm:p-8">
          <div class="grid size-11 place-items-center rounded-xl bg-brand-600 text-white"><UserPlus class="size-5" /></div>
          <h1 class="mt-5 text-2xl font-bold tracking-tight">创建用户账号</h1>
          <p class="mt-2 text-sm text-ink-500">注册后即可登录用户中心。</p>

          <form class="mt-7 space-y-4" @submit.prevent="submit">
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label class="label" for="username">账号 *</label>
                <input id="username" v-model="form.username" class="input" autocomplete="username" placeholder="用户名" />
              </div>
              <div>
                <label class="label" for="nickname">昵称</label>
                <input id="nickname" v-model="form.nickname" class="input" placeholder="如何称呼你" />
              </div>
            </div>
            <div>
              <label class="label" for="password">密码 *</label>
              <input id="password" v-model="form.password" type="password" class="input" autocomplete="new-password" placeholder="至少 8 位" />
            </div>
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label class="label" for="email">邮箱</label>
                <input id="email" v-model="form.email" type="email" class="input" placeholder="name@example.com" />
              </div>
              <div>
                <label class="label" for="phone">手机号</label>
                <input id="phone" v-model="form.phone" class="input" placeholder="选填" />
              </div>
            </div>

            <div v-if="captchaEnabled">
              <label class="label" for="captcha">验证码 *</label>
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
              {{ submitting ? "创建中..." : "创建账号" }}
              <ArrowRight v-if="!submitting" class="size-4" />
            </button>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>
