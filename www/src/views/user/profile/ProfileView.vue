<script setup lang="ts">
/** 个人资料：安全状态、密码、手机/邮箱绑定和注销。 */
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { ChevronDown, ImagePlus, KeyRound, Loader2, Mail, Monitor, ShieldCheck, Smartphone, Trash2 } from "@lucide/vue";

import Modal from "@/components/ui/Modal.vue";
import PageHeader from "@/components/ui/PageHeader.vue";
import { authApi } from "@/api/auth";
import type { UserSession } from "@/api/auth";
import { attachmentApi } from "@/api/attachments";
import { ApiError } from "@/lib/client";
import { useAuthStore } from "@/stores/auth";
import { toast } from "@/lib/toast";

const auth = useAuthStore();
const router = useRouter();
const passwordOpen = ref(false);
const uploadingAvatar = ref(false);
const sessions = ref<UserSession[]>([]);
const sessionsLoading = ref(false);
const sessionsOpen = ref(false);
const initials = computed(() => (auth.displayName || "U").slice(0, 1).toUpperCase());
const deleteOpen = ref(false);
const saving = ref(false);
const deleting = ref(false);
const error = ref("");
const deleteError = ref("");
const form = reactive({ oldPassword: "", newPassword: "", confirmPassword: "" });
const deleteForm = reactive({ password: "" });
const bindOpen = ref(false);
const bindTarget = ref<"phone" | "email">("phone");
const bindValue = ref("");
const bindSaving = ref(false);
const bindError = ref("");

const phoneBound = computed(() => Boolean(auth.user?.phone));
const emailBound = computed(() => Boolean(auth.user?.email));
const securityScore = computed(() => [true, phoneBound.value, emailBound.value].filter(Boolean).length);

/** 把 User-Agent 转成简短设备名称。 */
function deviceLabel(value?: string) {
  if (!value) return "未知设备";
  const browser = /Edg\//.test(value) ? "Edge"
    : /Firefox\//.test(value) ? "Firefox"
    : /Chrome\//.test(value) ? "Chrome"
    : /Safari\//.test(value) ? "Safari"
    : "浏览器";
  const system = /iPhone/.test(value) ? "iPhone"
    : /iPad/.test(value) ? "iPad"
    : /Android/.test(value) ? "Android"
    : /Mac OS X/.test(value) ? "macOS"
    : /Windows/.test(value) ? "Windows"
    : /Linux/.test(value) ? "Linux"
    : "未知系统";
  return `${browser} · ${system}`;
}

/** 隐藏手机号中间四位。 */
function maskPhone(value?: string) {
  if (!value) return "未绑定";
  return value.length >= 7 ? `${value.slice(0, 3)}****${value.slice(-4)}` : value;
}

/** 隐藏邮箱用户名中间部分。 */
function maskEmail(value?: string) {
  if (!value) return "未绑定";
  const [name, domain] = value.split("@");
  if (!domain || !name) return value;
  return `${name.slice(0, 2)}***@${domain}`;
}

/** 上传头像并立即保存。 */
async function uploadAvatar(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (!file) return;
  if (!file.type.startsWith("image/")) {
    toast.error("请选择图片文件");
    return;
  }
  if (file.size > 5 * 1024 * 1024) {
    toast.error("图片不能超过 5MB");
    return;
  }
  uploadingAvatar.value = true;
  try {
    const attachment = await attachmentApi.upload(file);
    const updated = await authApi.updateProfile({ avatar: attachment.url });
    auth.setUser(updated);
    toast.success("头像已更新");
  } catch (err) {
    toast.error("头像上传失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    uploadingAvatar.value = false;
    (event.target as HTMLInputElement).value = "";
  }
}

/** 加载登录设备。 */
async function loadSessions() {
  sessionsLoading.value = true;
  try {
    sessions.value = await authApi.sessions();
  } catch (err) {
    toast.error("设备列表加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    sessionsLoading.value = false;
  }
}

/** 下线指定设备。 */
async function revokeSession(sessionId: string) {
  try {
    await authApi.revokeSession(sessionId);
    sessions.value = sessions.value.filter((item) => item.sessionId !== sessionId);
    toast.success("设备已下线");
  } catch (err) {
    toast.error("下线失败", err instanceof ApiError ? err.message : "请稍后重试");
  }
}

onMounted(loadSessions);

/** 打开修改密码弹窗并清空表单。 */
function openPassword() {
  error.value = "";
  form.oldPassword = "";
  form.newPassword = "";
  form.confirmPassword = "";
  passwordOpen.value = true;
}

/** 校验并提交新密码。 */
async function changePassword() {
  error.value = "";
  if (!form.oldPassword || !form.newPassword) {
    error.value = "请填写原密码和新密码";
    return;
  }
  if (form.newPassword.length < 8) {
    error.value = "新密码至少 8 位";
    return;
  }
  if (form.newPassword !== form.confirmPassword) {
    error.value = "两次输入的新密码不一致";
    return;
  }
  saving.value = true;
  try {
    await authApi.changePassword(form.oldPassword, form.newPassword);
    passwordOpen.value = false;
    // 后端改密会吊销全部会话，前端必须同步清理登录态并回到登录页。
    auth.clear();
    toast.success("密码已更新", "请使用新密码登录");
    await router.replace({ name: "login" });
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "修改失败，请稍后重试";
  } finally {
    saving.value = false;
  }
}

/** 打开手机或邮箱绑定弹窗。 */
function openBind(target: "phone" | "email") {
  bindTarget.value = target;
  bindValue.value = target === "phone" ? (auth.user?.phone ?? "") : (auth.user?.email ?? "");
  bindError.value = "";
  bindOpen.value = true;
}

/** 保存手机号或邮箱。 */
async function saveBind() {
  bindError.value = "";
  if (bindTarget.value === "phone" && !bindValue.value.trim()) {
    bindError.value = "请输入手机号";
    return;
  }
  if (bindTarget.value === "email" && !bindValue.value.trim()) {
    bindError.value = "请输入邮箱";
    return;
  }
  bindSaving.value = true;
  try {
    const updated = await authApi.updateProfile(
      bindTarget.value === "phone"
        ? { phone: bindValue.value.trim() }
        : { email: bindValue.value.trim() },
    );
    auth.setUser(updated);
    bindOpen.value = false;
    toast.success(bindTarget.value === "phone" ? "手机号已更新" : "邮箱已更新");
  } catch (err) {
    bindError.value = err instanceof ApiError ? err.message : "保存失败，请稍后重试";
  } finally {
    bindSaving.value = false;
  }
}

/** 校验密码后注销账号。 */
async function deleteAccount() {
  deleteError.value = "";
  if (!deleteForm.password) {
    deleteError.value = "请输入当前密码确认";
    return;
  }
  deleting.value = true;
  try {
    await authApi.deleteAccount(deleteForm.password);
    auth.clear();
    await router.replace("/");
  } catch (err) {
    deleteError.value = err instanceof ApiError ? err.message : "注销失败，请稍后重试";
  } finally {
    deleting.value = false;
  }
}
</script>

<template>
  <div class="space-y-4">
    <PageHeader kicker="user / profile" title="个人资料" description="管理头像、登录密码、绑定信息和账户风险。" />

    <section class="overflow-hidden rounded-xl border border-ink-100 bg-white">
      <div class="flex items-center gap-4 p-5">
        <span class="grid size-16 shrink-0 place-items-center overflow-hidden rounded-full bg-gradient-to-br from-brand-500 to-brand-700 text-xl font-semibold text-white shadow-lg shadow-brand-500/20">
          <img v-if="auth.user?.avatar" :src="auth.user.avatar" alt="" class="size-full object-cover" />
          <span v-else>{{ initials }}</span>
        </span>
        <div class="min-w-0 flex-1">
          <div class="text-base font-semibold">{{ auth.displayName }}</div>
          <div class="mt-0.5 text-xs text-ink-400">头像会显示在个人中心和账户信息中。</div>
        </div>
        <label class="btn-outline btn-sm inline-flex cursor-pointer items-center gap-1.5">
          <Loader2 v-if="uploadingAvatar" class="size-3.5 animate-spin" />
          <ImagePlus v-else class="size-3.5" />
          {{ uploadingAvatar ? "上传中" : "更换头像" }}
          <input type="file" class="hidden" accept="image/*" :disabled="uploadingAvatar" @change="uploadAvatar" />
        </label>
      </div>
    </section>

    <!-- 安全状态 -->
    <section class="relative overflow-hidden rounded-xl border border-ink-100 bg-gradient-to-br from-white via-[#f4f8ff] to-[#eaf2ff] p-5">
      <div class="light-grid absolute inset-0 opacity-60" />
      <div class="relative flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div class="flex items-center gap-3">
          <span class="grid size-11 place-items-center rounded-xl bg-brand-600 text-white"><ShieldCheck class="size-5" /></span>
          <div>
            <div class="text-sm font-semibold">账户安全状态</div>
            <p class="mt-0.5 text-xs text-ink-400">已启用 {{ securityScore }} / 3 项安全保护</p>
          </div>
        </div>
        <div class="flex items-center gap-3 text-xs text-ink-500">
          <div class="h-1.5 w-32 overflow-hidden rounded-full bg-white"><div class="h-full rounded-full bg-brand-500" :style="{ width: `${(securityScore / 3) * 100}%` }" /></div>
          <span>{{ securityScore === 3 ? "安全性良好" : "建议完善" }}</span>
        </div>
      </div>
    </section>

    <!-- 安全项列表 -->
    <section class="overflow-hidden rounded-xl border border-ink-100 bg-white">
      <div class="border-b border-ink-50 px-5 py-4">
        <div class="tech-label text-brand-600">/ security settings /</div>
        <h2 class="mt-1 text-base font-semibold">安全设置</h2>
      </div>

      <div class="divide-y divide-ink-50">
        <div class="flex items-center gap-4 px-5 py-4">
          <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-600"><KeyRound class="size-4" /></span>
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium">登录密码</div>
            <div class="mt-0.5 text-xs text-ink-400">已设置，建议定期更换密码</div>
          </div>
          <button class="btn-outline btn-sm" @click="openPassword">修改密码</button>
        </div>

        <div class="flex items-center gap-4 px-5 py-4">
          <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-600"><Smartphone class="size-4" /></span>
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium">手机绑定</div>
            <div class="mt-0.5 text-xs text-ink-400">{{ maskPhone(auth.user?.phone) }}</div>
          </div>
          <button class="btn-ghost btn-sm" @click="openBind('phone')">{{ phoneBound ? "修改" : "绑定" }}</button>
        </div>

        <div class="flex items-center gap-4 px-5 py-4">
          <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-600"><Mail class="size-4" /></span>
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium">邮箱绑定</div>
            <div class="mt-0.5 text-xs text-ink-400">{{ maskEmail(auth.user?.email) }}</div>
          </div>
          <button class="btn-ghost btn-sm" @click="openBind('email')">{{ emailBound ? "修改" : "绑定" }}</button>
        </div>

        <button class="flex w-full items-center gap-4 px-5 py-4 text-left" @click="sessionsOpen = !sessionsOpen">
          <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-brand-50 text-brand-600"><Monitor class="size-4" /></span>
          <div class="min-w-0 flex-1">
            <div class="text-sm font-medium">登录设备</div>
            <div class="mt-0.5 text-xs text-ink-400">共 {{ sessions.length }} 台设备，点击{{ sessionsOpen ? "收起" : "展开" }}</div>
          </div>
          <ChevronDown :class="['size-4 text-ink-400 transition-transform', sessionsOpen ? 'rotate-180' : '']" />
        </button>
        <div v-if="sessionsOpen" class="space-y-2 px-5 pb-4">
          <div v-for="item in sessions" :key="item.sessionId" class="flex items-center gap-3 rounded-lg border border-ink-50 px-3 py-3">
            <span class="grid size-9 shrink-0 place-items-center rounded-lg bg-brand-50 text-brand-600"><Monitor class="size-4" /></span>
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm font-medium" :title="item.userAgent">{{ deviceLabel(item.userAgent) }}</div>
              <div class="mt-0.5 text-xs text-ink-400">{{ item.ip || "未知 IP" }} · 最近活跃 {{ new Date(item.lastSeenAt).toLocaleString("zh-CN") }}</div>
            </div>
            <span v-if="item.current" class="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-mint-500/10 px-2.5 py-1 text-xs font-medium text-mint-500"><span class="size-1.5 rounded-full bg-mint-500" /> 当前设备</span>
            <button v-else class="btn-ghost btn-sm shrink-0" @click="revokeSession(item.sessionId)">下线</button>
          </div>
        </div>
        <div v-if="sessionsLoading" class="px-5 py-4 text-xs text-ink-400">正在加载登录设备...</div>
      </div>
    </section>

    <!-- 危险操作 -->
    <section class="overflow-hidden rounded-xl border border-red-100 bg-white">
      <div class="border-b border-red-50 bg-red-50/40 px-5 py-3 text-sm font-medium text-red-700">危险操作</div>
      <div class="flex flex-col justify-between gap-4 px-5 py-4 sm:flex-row sm:items-center">
        <div>
          <div class="text-sm font-medium">注销账号</div>
          <div class="mt-0.5 text-xs text-ink-400">注销后账号无法登录，个人资料和地址会被删除。</div>
        </div>
        <button class="btn inline-flex items-center gap-2 rounded-lg border border-red-200 bg-white px-3 py-2 text-xs font-medium text-red-600 hover:bg-red-50" @click="deleteOpen = true"><Trash2 class="size-3.5" /> 注销账号</button>
      </div>
    </section>

    <!-- 绑定手机 / 邮箱 -->
    <Modal :open="bindOpen" :title="bindTarget === 'phone' ? '修改手机号' : '修改邮箱'" :description="bindTarget === 'phone' ? '手机号用于账户联系和订单通知。' : '邮箱用于账户安全和通知。'" @close="bindOpen = false">
      <div>
        <label class="label">{{ bindTarget === "phone" ? "手机号" : "邮箱" }}</label>
        <input v-model="bindValue" :type="bindTarget === 'email' ? 'email' : 'text'" class="input" :placeholder="bindTarget === 'phone' ? '请输入手机号' : 'name@example.com'" @keyup.enter="saveBind" />
      </div>
      <div v-if="bindError" class="mt-3 rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-sm text-red-600">{{ bindError }}</div>
      <template #footer>
        <button class="btn-outline" :disabled="bindSaving" @click="bindOpen = false">取消</button>
        <button class="btn-brand" :disabled="bindSaving" @click="saveBind">{{ bindSaving ? "保存中..." : "确认保存" }}</button>
      </template>
    </Modal>

    <!-- 修改密码 -->
    <Modal :open="passwordOpen" title="修改登录密码" description="修改后建议使用新密码重新登录。" @close="passwordOpen = false">
      <div class="space-y-4">
        <div><label class="label" for="old">原密码</label><input id="old" v-model="form.oldPassword" type="password" class="input" autocomplete="current-password" /></div>
        <div><label class="label" for="new">新密码</label><input id="new" v-model="form.newPassword" type="password" class="input" autocomplete="new-password" placeholder="至少 8 位" /></div>
        <div><label class="label" for="confirm">确认新密码</label><input id="confirm" v-model="form.confirmPassword" type="password" class="input" autocomplete="new-password" /></div>
        <div v-if="error" class="rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-sm text-red-600">{{ error }}</div>
      </div>
      <template #footer>
        <button class="btn-outline" :disabled="saving" @click="passwordOpen = false">取消</button>
        <button class="btn-brand" :disabled="saving" @click="changePassword"><KeyRound class="size-4" /> {{ saving ? "保存中..." : "确认修改" }}</button>
      </template>
    </Modal>

    <!-- 注销账号 -->
    <Modal :open="deleteOpen" title="确认注销账号" description="此操作不可撤销，请输入当前密码确认。" @close="deleteOpen = false">
      <div class="rounded-xl border border-red-100 bg-red-50 p-4 text-sm text-red-700">注销后将立即退出登录，账号数据不可恢复。</div>
      <div class="mt-4"><label class="label" for="delete-password">当前密码</label><input id="delete-password" v-model="deleteForm.password" type="password" class="input" autocomplete="current-password" /></div>
      <div v-if="deleteError" class="mt-3 text-sm text-red-600">{{ deleteError }}</div>
      <template #footer>
        <button class="btn-outline" :disabled="deleting" @click="deleteOpen = false">取消</button>
        <button class="btn bg-red-600 px-4 py-2.5 text-white hover:bg-red-700" :disabled="deleting" @click="deleteAccount"><Trash2 class="size-4" /> {{ deleting ? "处理中..." : "确认注销" }}</button>
      </template>
    </Modal>
  </div>
</template>
