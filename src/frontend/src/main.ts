import "dayjs/locale/ru";
import "element-plus/dist/index.css";

import * as ElementPlusIconsVue from "@element-plus/icons-vue";

import App from "./App.vue";
import ElementPlus from "element-plus";
import { createApp } from "vue";
import router from "./router";
import ruLang from "element-plus/dist/locale/ru.mjs";

const app = createApp(App);
for (const [
    key,
    component
] of Object.entries(ElementPlusIconsVue)) {
    app.component(key, component);
}
app.use(ElementPlus, { locale: ruLang });
app.use(router);
app.mount("#app");
