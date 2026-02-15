import { createRouter, createWebHistory } from "vue-router";

import Error404Page from "@/pages/Error404Page.vue";
import HomePage from "@/pages/HomePage.vue";
import InstructionPage from "@/pages/InstructionPage.vue";
import RequestsPage from "@/pages/RequestsPage.vue";
import RolesSettings from "@/pages/RolesSettings.vue";
import WarehousePage from "@/pages/WarehousePage.vue";

const routes = [
    {
        path: "/",
        name: "HomePage",
        component: HomePage
    },
    {
        path: "/requests",
        name: "RequestsPage",
        component: RequestsPage
    },
    {
        path: "/warehouse",
        name: "WarehousePage",
        component: WarehousePage
    },
    {
        path: "/roles_settings",
        name: "RolesSettings",
        component: RolesSettings
    },
    {
        path: "/:catchAll(.*)",
        name: "Err404",
        component: Error404Page
    },
    {
        path: "/instruction",
        name: "InstructionPage",
        component: InstructionPage
    }
];
const router = createRouter({
    history: createWebHistory(),
    routes: routes
});

export default router;
