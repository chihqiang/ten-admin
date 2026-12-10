<script setup lang="ts">
/** 自封装弹窗：遮罩、Esc 关闭、滚动锁定、焦点锁定和焦点恢复。 */
import { nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from "vue";

const props = withDefaults(defineProps<{ open: boolean; title: string; description?: string; width?: string }>(), {
  description: "",
  width: "max-w-lg",
});
const emit = defineEmits<{ close: [] }>();

const panel = ref<HTMLElement | null>(null);
const titleId = useId();
const descriptionId = useId();
let previousFocus: HTMLElement | null = null;

const focusableSelector = [
  "a[href]",
  "button:not([disabled])",
  "input:not([disabled])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "[tabindex]:not([tabindex='-1'])",
].join(",");

/** 获取当前可见的可聚焦元素。 */
function focusables(): HTMLElement[] {
  if (!panel.value) return [];
  return Array.from(panel.value.querySelectorAll<HTMLElement>(focusableSelector)).filter((el) => el.offsetParent !== null);
}

/** 处理 Esc 关闭和 Tab 焦点循环。 */
function onKeydown(event: KeyboardEvent) {
  if (!props.open) return;
  if (event.key === "Escape") {
    event.preventDefault();
    emit("close");
    return;
  }
  if (event.key !== "Tab") return;

  const items = focusables();
  if (items.length === 0) {
    event.preventDefault();
    panel.value?.focus();
    return;
  }
  const first = items[0]!;
  const last = items[items.length - 1]!;
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

/** 打开时锁定滚动并聚焦，关闭时恢复焦点。 */
async function activate(open: boolean) {
  if (open) {
    previousFocus = document.activeElement as HTMLElement | null;
    document.body.style.overflow = "hidden";
    await nextTick();
    (focusables()[0] ?? panel.value)?.focus();
  } else {
    document.body.style.overflow = "";
    previousFocus?.focus();
    previousFocus = null;
  }
}

watch(() => props.open, activate, { immediate: true });

onMounted(() => document.addEventListener("keydown", onKeydown));
onBeforeUnmount(() => {
  document.removeEventListener("keydown", onKeydown);
  document.body.style.overflow = "";
});
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="open" class="fixed inset-0 z-[100] flex items-center justify-center bg-ink-950/45 p-4 backdrop-blur-sm" @mousedown.self="emit('close')">
        <Transition
          appear
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="translate-y-2 scale-[0.98] opacity-0"
          enter-to-class="translate-y-0 scale-100 opacity-100"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="translate-y-0 scale-100 opacity-100"
          leave-to-class="translate-y-2 scale-[0.98] opacity-0"
        >
          <div
            ref="panel"
            role="dialog"
            aria-modal="true"
            :aria-labelledby="titleId"
            :aria-describedby="description ? descriptionId : undefined"
            tabindex="-1"
            :class="['card max-h-[calc(100vh-2rem)] w-full overflow-hidden outline-none', width]"
          >
            <div class="flex items-start justify-between gap-4 border-b border-ink-100 px-5 py-4">
              <div>
                <h2 :id="titleId" class="text-lg font-semibold text-ink-900">{{ title }}</h2>
                <p v-if="description" :id="descriptionId" class="mt-1 text-sm text-ink-500">{{ description }}</p>
              </div>
              <button type="button" class="grid size-9 shrink-0 place-items-center rounded-lg text-ink-400 hover:bg-ink-100 hover:text-ink-900" aria-label="关闭" @click="emit('close')">
                <svg viewBox="0 0 24 24" class="size-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M18 6 6 18M6 6l12 12" /></svg>
              </button>
            </div>
            <div class="max-h-[calc(100vh-12rem)] overflow-y-auto p-5">
              <slot />
            </div>
            <div v-if="$slots.footer" class="flex justify-end gap-2 border-t border-ink-100 bg-ink-50/50 px-5 py-4">
              <slot name="footer" />
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
