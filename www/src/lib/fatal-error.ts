/** 全局致命错误状态。 */
import { shallowRef } from "vue";

/** 当前不可恢复的前端错误。 */
export const fatalError = shallowRef<Error | null>(null);

/** 记录并展示全局错误页。 */
export function setFatalError(error: unknown): void {
  fatalError.value = error instanceof Error ? error : new Error(String(error));
}

/** 清除全局错误，回到正常路由。 */
export function clearFatalError(): void {
  fatalError.value = null;
}
