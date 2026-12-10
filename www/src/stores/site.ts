import { computed, ref } from "vue";
import { defineStore } from "pinia";

import { authApi } from "@/api/auth";
import type { AuthConfig } from "@/api/auth";

/** 站点公开配置。首次读取后缓存，其他页面直接复用。 */
export const useSiteStore = defineStore("site", () => {
  const config = ref<AuthConfig>({ captchaEnabled: false, passkeyEnabled: false });
  const loaded = ref(false);
  const loading = ref(false);
  let pending: Promise<AuthConfig> | null = null;

  const captchaEnabled = computed(() => config.value.captchaEnabled);
  const passkeyEnabled = computed(() => config.value.passkeyEnabled);

  async function load(force = false) {
    if (loaded.value && !force) return config.value;
    if (pending) return pending;
    loading.value = true;
    pending = authApi.config()
      .then((next) => {
        config.value = next;
        loaded.value = true;
        return next;
      })
      .finally(() => {
        loading.value = false;
        pending = null;
      });
    return pending;
  }

  return { config, loaded, loading, captchaEnabled, passkeyEnabled, load };
});
