import { createSSRApp } from "vue";
import App from "./App.vue";
// uni-app 从这里创建应用。默认首页由 pages.json 指向车行展厅，车辆分享卡片则直达详情页。
export function createApp() {
  return { app: createSSRApp(App) };
}
