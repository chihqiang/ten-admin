<script setup lang="ts">
/** 收货地址：列表、新增、编辑和省市区级联。 */
import { computed, onMounted, reactive, ref } from "vue";
import { Check, Home, Loader2, MapPin, Pencil, Phone, Plus, Star, Trash2 } from "@lucide/vue";

import Modal from "@/components/ui/Modal.vue";
import { addressApi } from "@/api/addresses";
import { ApiError } from "@/lib/client";
import { toast } from "@/lib/toast";
import type { UserAddress } from "@/api/addresses";
import RegionPicker, { type RegionValue } from "@/components/ui/RegionPicker.vue";
import ErrorBanner from "@/components/ui/ErrorBanner.vue";
import PageHeader from "@/components/ui/PageHeader.vue";

const addresses = ref<UserAddress[]>([]);
const loading = ref(true);
const formOpen = ref(false);
const saving = ref(false);
const formError = ref("");
const error = ref("");
const deleteTarget = ref<UserAddress | null>(null);
const deleting = ref(false);
const editingId = ref(0);

const form = reactive({
  receiver: "",
  phone: "",
  provinceCode: "",
  cityCode: "",
  districtCode: "",
  detail: "",
  postalCode: "",
  isDefault: false,
});

/** 加载收货地址列表。 */
async function load() {
  loading.value = true;
  error.value = "";
  try {
    addresses.value = await addressApi.list();
  } catch (err) {
    error.value = err instanceof ApiError ? err.message : "地址加载失败，请重试";
    toast.error("地址加载失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    loading.value = false;
  }
}

/** 重置地址表单。 */
function resetForm() {
  editingId.value = 0;
  Object.assign(form, {
    receiver: "", phone: "", provinceCode: "", cityCode: "", districtCode: "",
    detail: "", postalCode: "", isDefault: false,
  });
  formError.value = "";
}

/** 打开新增地址弹窗。 */
async function openCreate() {
  resetForm();
  formOpen.value = true;
}

/** 打开编辑地址弹窗并回填。 */
async function openEdit(address: UserAddress) {
  resetForm();
  editingId.value = address.id;
  Object.assign(form, {
    receiver: address.receiver,
    phone: address.phone,
    provinceCode: address.provinceCode,
    cityCode: address.cityCode,
    districtCode: address.districtCode,
    detail: address.detail,
    postalCode: address.postalCode,
    isDefault: address.isDefault,
  });
  formOpen.value = true;
}

const regionValue = computed<RegionValue>(() => ({
  provinceCode: form.provinceCode,
  cityCode: form.cityCode,
  districtCode: form.districtCode,
}));

function updateRegion(value: RegionValue) {
  form.provinceCode = value.provinceCode;
  form.cityCode = value.cityCode;
  form.districtCode = value.districtCode;
}

/** 校验并保存地址。 */
async function save() {
  formError.value = "";
  if (!form.receiver.trim() || !form.phone.trim() || !form.detail.trim()) {
    formError.value = "请填写收货人、电话和详细地址";
    return;
  }
  if (!form.provinceCode || !form.cityCode || !form.districtCode) {
    formError.value = "请选择完整的省市区";
    return;
  }
  saving.value = true;
  try {
    const payload = {
      receiver: form.receiver.trim(),
      phone: form.phone.trim(),
      provinceCode: form.provinceCode,
      cityCode: form.cityCode,
      districtCode: form.districtCode,
      detail: form.detail.trim(),
      postalCode: form.postalCode.trim(),
      isDefault: form.isDefault,
    };
    if (editingId.value) {
      await addressApi.update(editingId.value, payload);
    } else {
      await addressApi.create(payload);
    }
    formOpen.value = false;
    await load();
  } catch (err) {
    formError.value = err instanceof ApiError ? err.message : "保存失败";
  } finally {
    saving.value = false;
  }
}

/** 设为默认地址。 */
async function setDefault(address: UserAddress) {
  try {
    await addressApi.setDefault(address.id);
    await load();
  } catch (err) {
    toast.error("设置失败", err instanceof ApiError ? err.message : "请稍后重试");
  }
}

/** 删除选中的地址。 */
async function remove() {
  if (!deleteTarget.value) return;
  deleting.value = true;
  try {
    await addressApi.remove(deleteTarget.value.id);
    deleteTarget.value = null;
    await load();
  } catch (err) {
    toast.error("删除失败", err instanceof ApiError ? err.message : "请稍后重试");
  } finally {
    deleting.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="space-y-6">
    <PageHeader kicker="user / addresses" title="收货地址" description="管理账户使用的收货地址。">
      <button class="btn-brand" @click="openCreate"><Plus class="size-4" /> 新增地址</button>
    </PageHeader>

    <ErrorBanner v-if="error" :message="error" @retry="load" />

    <div v-if="loading" class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <div v-for="i in 2" :key="i" class="card h-36 animate-pulse bg-ink-50" />
    </div>
    <div v-else-if="addresses.length === 0" class="card flex flex-col items-center justify-center px-6 py-10 text-center">
      <div class="grid size-12 place-items-center rounded-full bg-ink-100 text-ink-400"><MapPin class="size-5" /></div>
      <h2 class="mt-4 text-base font-semibold">还没有收货地址</h2>
      <p class="mt-1 text-sm text-ink-500">添加一个地址，下单时可以直接使用。</p>
      <button class="btn-outline mt-5" @click="openCreate"><Plus class="size-4" /> 新增地址</button>
    </div>
    <div v-else class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <article v-for="address in addresses" :key="address.id" class="card tech-corners relative p-4 transition hover:border-brand-200">
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-2">
            <div class="grid size-8 place-items-center rounded-lg bg-brand-600 text-white"><Home class="size-4" /></div>
            <div>
              <div class="flex items-center gap-2"><span class="font-semibold">{{ address.receiver }}</span><span v-if="address.isDefault" class="rounded-full bg-brand-50 px-2 py-0.5 text-[10px] font-medium text-brand-600">默认</span></div>
              <div class="mt-0.5 flex items-center gap-1 text-xs text-ink-400"><Phone class="size-3" />{{ address.phone }}</div>
            </div>
          </div>
          <div class="flex gap-1">
            <button class="grid size-8 place-items-center rounded-lg text-ink-400 hover:bg-ink-100 hover:text-ink-900" title="编辑" @click="openEdit(address)"><Pencil class="size-3.5" /></button>
            <button class="grid size-8 place-items-center rounded-lg text-ink-400 hover:bg-red-50 hover:text-red-600" title="删除" @click="deleteTarget = address"><Trash2 class="size-3.5" /></button>
          </div>
        </div>
        <p class="mt-3 text-sm leading-6 text-ink-600">{{ address.province }} {{ address.city }} {{ address.district }}<br />{{ address.detail }}</p>
        <div class="mt-3 flex items-center justify-between border-t border-ink-100 pt-2.5">
          <span class="text-xs text-ink-400">{{ address.postalCode || "未填写邮编" }}</span>
          <button v-if="!address.isDefault" class="inline-flex items-center gap-1 text-xs font-medium text-brand-600 hover:text-brand-700" @click="setDefault(address)"><Star class="size-3.5" /> 设为默认</button>
          <span v-else class="inline-flex items-center gap-1 text-xs text-mint-500"><Check class="size-3.5" /> 默认地址</span>
        </div>
      </article>
    </div>

    <Modal :open="formOpen" :title="editingId ? '编辑收货地址' : '新增收货地址'" description="请填写真实有效的收货信息。" width="max-w-md" @close="formOpen = false">
      <form class="space-y-4" @submit.prevent="save">
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <div><label class="label">收货人 *</label><input v-model="form.receiver" class="input" maxlength="32" placeholder="姓名" /></div>
          <div><label class="label">联系电话 *</label><input v-model="form.phone" class="input" maxlength="32" placeholder="手机号" /></div>
        </div>
        <div>
          <label class="label">所在地区 *</label>
          <RegionPicker :model-value="regionValue" @update:model-value="updateRegion" />
        </div>
        <div><label class="label">详细地址 *</label><input v-model="form.detail" class="input" maxlength="255" placeholder="街道、门牌号等" /></div>
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <div><label class="label">邮政编码</label><input v-model="form.postalCode" class="input" maxlength="16" placeholder="选填" /></div>
          <label v-if="!editingId" class="flex items-end gap-2 pb-3 text-sm text-ink-600"><input v-model="form.isDefault" type="checkbox" class="size-4 rounded border-ink-300" /> 设为默认地址</label>
        </div>
        <div v-if="formError" class="rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-sm text-red-600">{{ formError }}</div>
        <div class="flex justify-end gap-2 border-t border-ink-100 pt-4">
          <button type="button" class="btn-outline" :disabled="saving" @click="formOpen = false">取消</button>
          <button type="submit" class="btn-brand" :disabled="saving"><Loader2 v-if="saving" class="size-4 animate-spin" /> 保存地址</button>
        </div>
      </form>
    </Modal>

    <Modal :open="Boolean(deleteTarget)" title="删除收货地址" description="删除后无法恢复。" width="max-w-sm" @close="deleteTarget = null">
      <p class="text-sm leading-7 text-ink-600">确定删除「{{ deleteTarget?.receiver }}」的地址吗？</p>
      <template #footer>
        <button class="btn-outline" :disabled="deleting" @click="deleteTarget = null">取消</button>
        <button class="btn bg-red-600 px-4 py-2.5 text-white hover:bg-red-700" :disabled="deleting" @click="remove"><Loader2 v-if="deleting" class="size-4 animate-spin" /> 确认删除</button>
      </template>
    </Modal>
  </div>
</template>
