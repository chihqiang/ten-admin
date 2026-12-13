/** 应用入口：创建 Vue、Pinia、Router 并挂载。 */
import { createApp } from "vue";
import { createPinia } from "pinia";

import App from "@/App.vue";
import router from "@/router";
import { setFatalError } from "@/lib/fatal-error";
import "@/assets/main.css";

const app = createApp(App);
const pinia = createPinia();

// Vue 组件树之外的异常也进入统一错误页。
app.config.errorHandler = (error) => setFatalError(error);
// 路由懒加载 chunk 失败时给出可恢复的错误页。
router.onError((error) => setFatalError(error));
// 未处理的 Promise 拒绝同样兜底。
window.addEventListener("unhandledrejection", (event) => setFatalError(event.reason));
app.use(pinia);
app.use(router);

app.mount("#app");
