/** 全局 Toast 状态，组件通过 ToastHost 以浮层渲染。 */
import { ref } from "vue";

export type ToastKind = "success" | "error" | "info";

export interface ToastItem {
  id: number;
  kind: ToastKind;
  title: string;
  description?: string;
}

/** 当前展示中的 Toast。 */
export const toasts = ref<ToastItem[]>([]);
let seed = 0;

/** 追加一条 Toast，默认 3.5 秒后移除。 */
export function showToast(kind: ToastKind, title: string, description?: string, duration = 3500): number {
  const id = ++seed;
  toasts.value.push({ id, kind, title, description });
  if (duration > 0) window.setTimeout(() => dismissToast(id), duration);
  return id;
}

/** 关闭指定 Toast。 */
export function dismissToast(id: number): void {
  toasts.value = toasts.value.filter((item) => item.id !== id);
}

/** 业务侧使用的 Toast 快捷方法。 */
export const toast = {
  success: (title: string, description?: string) => showToast("success", title, description),
  error: (title: string, description?: string) => showToast("error", title, description, 4500),
  info: (title: string, description?: string) => showToast("info", title, description),
};
