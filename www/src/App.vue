<script setup lang="ts">
/** 应用根组件：捕获子树运行错误并切换到统一错误页。 */
import { onErrorCaptured } from "vue";

import FatalError from "@/components/feedback/FatalError.vue";
import ToastHost from "@/components/ui/ToastHost.vue";
import { clearFatalError, fatalError, setFatalError } from "@/lib/fatal-error";

onErrorCaptured((error) => {
  setFatalError(error);
  return false;
});

/** 清除错误并重新加载当前页面。 */
function retry() {
  clearFatalError();
  window.location.reload();
}
</script>

<template>
  <FatalError v-if="fatalError" :error="fatalError" @retry="retry" />
  <RouterView v-else />
  <ToastHost />
</template>
