<script setup lang="ts">
/** 省市区三级级联选择器。 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Check, ChevronDown, Loader2, MapPin } from "@lucide/vue";

import { regionApi } from "@/api/regions";
import type { Region } from "@/api/regions";

export interface RegionValue {
  provinceCode: string;
  cityCode: string;
  districtCode: string;
}

const props = defineProps<{ modelValue: RegionValue }>();
const emit = defineEmits<{ "update:modelValue": [value: RegionValue] }>();

const root = ref<HTMLElement | null>(null);
const open = ref(false);
const loading = ref(false);
const error = ref("");
const provinces = ref<Region[]>([]);
const cities = ref<Region[]>([]);
const districts = ref<Region[]>([]);
let loadedProvince = "";
let loadedCity = "";

const selectedProvince = computed(() => provinces.value.find((item) => item.code === props.modelValue.provinceCode));
const selectedCity = computed(() => cities.value.find((item) => item.code === props.modelValue.cityCode));
const selectedDistrict = computed(() => districts.value.find((item) => item.code === props.modelValue.districtCode));
const display = computed(() => {
  const names = [selectedProvince.value?.name, selectedCity.value?.name, selectedDistrict.value?.name].filter(Boolean);
  return names.length ? names.join(" / ") : "";
});

/** 点击选择器外部时关闭。 */
function closeOnOutside(event: MouseEvent) {
  if (!root.value?.contains(event.target as Node)) open.value = false;
}
/** Esc 关闭选择面板。 */
function closeOnEscape(event: KeyboardEvent) {
  if (event.key === "Escape") open.value = false;
}

/** 加载省级区划，只请求一次。 */
async function loadProvinces() {
  if (provinces.value.length) return;
  loading.value = true;
  error.value = "";
  try {
    provinces.value = await regionApi.children("0");
  } catch {
    error.value = "行政区划加载失败，请重试";
  } finally {
    loading.value = false;
  }
}

/** 加载指定省份下的城市。 */
async function loadCities(code: string) {
  if (!code) {
    cities.value = [];
    return;
  }
  if (loadedProvince === code && cities.value.length) return;
  loading.value = true;
  error.value = "";
  try {
    cities.value = await regionApi.children(code);
    loadedProvince = code;
  } catch {
    error.value = "城市加载失败，请重试";
  } finally {
    loading.value = false;
  }
}

/** 加载指定城市下的区县。 */
async function loadDistricts(code: string) {
  if (!code) {
    districts.value = [];
    return;
  }
  if (loadedCity === code && districts.value.length) return;
  loading.value = true;
  error.value = "";
  try {
    districts.value = await regionApi.children(code);
    loadedCity = code;
  } catch {
    error.value = "区县加载失败，请重试";
  } finally {
    loading.value = false;
  }
}

/** 加载失败后重试整条链路。 */
async function retry() {
  provinces.value = [];
  cities.value = [];
  districts.value = [];
  loadedProvince = "";
  loadedCity = "";
  await ensureValue(props.modelValue);
}

/** 根据当前值补齐省市区列表。 */
async function ensureValue(value: RegionValue) {
  await loadProvinces();
  if (!provinces.value.length) return;
  if (value.provinceCode) await loadCities(value.provinceCode);
  if (value.cityCode) await loadDistricts(value.cityCode);
}

/** 选择省份，清空并加载城市。 */
async function chooseProvince(region: Region) {
  emit("update:modelValue", { provinceCode: region.code, cityCode: "", districtCode: "" });
  cities.value = [];
  districts.value = [];
  loadedProvince = "";
  loadedCity = "";
  await loadCities(region.code);
}

/** 选择城市，清空并加载区县。 */
async function chooseCity(region: Region) {
  emit("update:modelValue", {
    provinceCode: props.modelValue.provinceCode,
    cityCode: region.code,
    districtCode: "",
  });
  districts.value = [];
  loadedCity = "";
  await loadDistricts(region.code);
}

/** 选择区县并关闭面板。 */
function chooseDistrict(region: Region) {
  emit("update:modelValue", {
    provinceCode: props.modelValue.provinceCode,
    cityCode: props.modelValue.cityCode,
    districtCode: region.code,
  });
  open.value = false;
}

/** 展开/收起面板。 */
async function toggle() {
  open.value = !open.value;
  if (open.value) await ensureValue(props.modelValue);
}

watch(
  () => props.modelValue,
  (value) => { if (value.provinceCode) void ensureValue(value); },
  { deep: true, immediate: true },
);

onMounted(() => {
  document.addEventListener("mousedown", closeOnOutside);
  document.addEventListener("keydown", closeOnEscape);
});
onBeforeUnmount(() => {
  document.removeEventListener("mousedown", closeOnOutside);
  document.removeEventListener("keydown", closeOnEscape);
});
</script>

<template>
  <div ref="root" class="relative">
    <button
      type="button"
      :class="['input flex items-center justify-between gap-2 text-left', !display && 'text-ink-400']"
      :aria-expanded="open"
      @click="toggle"
    >
      <span class="flex min-w-0 items-center gap-2">
        <MapPin class="size-4 shrink-0 text-ink-400" />
        <span class="truncate">{{ display || "请选择省 / 市 / 区" }}</span>
      </span>
      <ChevronDown :class="['size-4 shrink-0 text-ink-400 transition-transform duration-200', open && 'rotate-180']" />
    </button>

    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="translate-y-1 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-100 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-1 opacity-0"
    >
      <div v-if="open" class="absolute z-50 mt-1 w-full overflow-hidden rounded-lg border border-ink-100 bg-white shadow-xl shadow-ink-950/10">
        <div class="flex items-center justify-between border-b border-ink-50 px-2.5 py-1.5 text-[10px] text-ink-400">
          <span class="tech-label text-ink-300">region selector</span>
          <Loader2 v-if="loading" class="size-3 animate-spin text-brand-500" />
        </div>
        <div v-if="error" class="flex items-center justify-between gap-2 border-b border-red-100 bg-red-50 px-2.5 py-1.5 text-[10px] text-red-600">
          <span>{{ error }}</span>
          <button type="button" class="underline" @click="retry">重试</button>
        </div>
        <div class="grid grid-cols-3 divide-x divide-ink-50">
          <div class="min-w-0">
            <div class="border-b border-ink-50 px-2 py-1 text-[10px] font-medium text-ink-400">省份</div>
            <div class="max-h-44 overflow-y-auto p-0.5">
              <button
                v-for="region in provinces"
                :key="region.code"
                type="button"
                :class="['flex w-full items-center justify-between gap-1 rounded px-1.5 py-1 text-left text-[11px] transition', modelValue.provinceCode === region.code ? 'bg-brand-50 font-medium text-brand-700' : 'text-ink-600 hover:bg-ink-50']"
                @click="chooseProvince(region)"
              >
                <span class="truncate">{{ region.name }}</span>
                <Check v-if="modelValue.provinceCode === region.code" class="size-3 shrink-0" />
              </button>
            </div>
          </div>
          <div class="min-w-0">
            <div class="border-b border-ink-50 px-2 py-1 text-[10px] font-medium text-ink-400">城市</div>
            <div class="max-h-44 overflow-y-auto p-0.5">
              <div v-if="!modelValue.provinceCode" class="px-2 py-5 text-center text-[10px] text-ink-300">先选省份</div>
              <button
                v-for="region in cities"
                :key="region.code"
                type="button"
                :class="['flex w-full items-center justify-between gap-1 rounded px-1.5 py-1 text-left text-[11px] transition', modelValue.cityCode === region.code ? 'bg-brand-50 font-medium text-brand-700' : 'text-ink-600 hover:bg-ink-50']"
                @click="chooseCity(region)"
              >
                <span class="truncate">{{ region.name }}</span>
                <Check v-if="modelValue.cityCode === region.code" class="size-3 shrink-0" />
              </button>
            </div>
          </div>
          <div class="min-w-0">
            <div class="border-b border-ink-50 px-2 py-1 text-[10px] font-medium text-ink-400">区县</div>
            <div class="max-h-44 overflow-y-auto p-0.5">
              <div v-if="!modelValue.cityCode" class="px-2 py-5 text-center text-[10px] text-ink-300">先选城市</div>
              <button
                v-for="region in districts"
                :key="region.code"
                type="button"
                :class="['flex w-full items-center justify-between gap-1 rounded px-1.5 py-1 text-left text-[11px] transition', modelValue.districtCode === region.code ? 'bg-brand-50 font-medium text-brand-700' : 'text-ink-600 hover:bg-ink-50']"
                @click="chooseDistrict(region)"
              >
                <span class="truncate">{{ region.name }}</span>
                <Check v-if="modelValue.districtCode === region.code" class="size-3 shrink-0" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>
