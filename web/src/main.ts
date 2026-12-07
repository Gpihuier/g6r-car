import { createApp } from "vue";
import App from "./App.vue";
import "./style.css";
// 工作台挂载后由 App.vue 恢复会话：先确定账号管理的店铺，再加载该店库存与预约。
createApp(App).mount("#app");
