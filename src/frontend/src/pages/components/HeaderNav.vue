<template>
    <el-header>
        <el-row
            justify="space-between"
            align="middle">
            <el-col :span="8">
                <slot />
            </el-col>
            <el-col :span="8">
                <NavButtons :tabs="tabs" />
            </el-col>
            <el-col :span="8">
                <el-row justify="end">
                    <div style="margin-right: 20px">
                        <el-tooltip
                            effect="light"
                            content="телеграм-бот для уведомлений"
                            placement="bottom">
                            <el-button
                                v-if="showTgButton"
                                id="tgIcon"
                                circle
                                type="primary"
                                @click="buttonsAction.tgbot">
                                <el-icon><promotion /></el-icon>
                            </el-button>
                        </el-tooltip>
                        <el-tooltip
                            effect="light"
                            content="перезагрузить страницу"
                            placement="bottom">
                            <el-button
                                id="refreshIcon"
                                circle
                                type="primary"
                                @click="buttonsAction.reload">
                                <el-icon><refresh /></el-icon>
                            </el-button>
                        </el-tooltip>
                        <el-tooltip
                            effect="light"
                            content="инструкция"
                            placement="bottom">
                            <el-button
                                id="instructionIcon"
                                circle
                                type="primary"
                                @click="buttonsAction.faq">
                                <el-icon><info-filled /></el-icon>
                            </el-button>
                        </el-tooltip>
                    </div>
                </el-row>
            </el-col>
        </el-row>
    </el-header>
</template>

<script setup lang="ts">
import { inject, computed, reactive } from "vue";
import NavButtons from "./NavButtons.vue";
import ServiceAPI from "@/api";
import { useRouter } from "vue-router";
const api: ServiceAPI = inject("api", new ServiceAPI());
const router = useRouter();
const tabs = computed(() => [
    {
        index: 1,
        id: "homeItem",
        name: "/",
        label: "Домой",
        show: true
    },
    {
        index: 2,
        id: "requestsItem",
        name: "/requests",
        label: "Заявки",
        show: true
    },
    {
        index: 3,
        id: "warehouseItem",
        name: "/warehouse",
        label: "Каталог",
        show: [
            "executor",
            "admin"
        ].includes(api.appInfo.role)
    },
    {
        index: 4,
        id: "rolesSettingsItem",
        name: "/roles_settings",
        label: "Настройка ролей",
        show: api.appInfo.role === "admin"
    }
]);

const buttonsAction = reactive({
    tgbot: () => window.open(`https://t.me/${api.appInfo.tg_bot_name}`, "_blank"),
    reload: () => location.reload(),
    faq: () => router.push("/instruction")
});
const showTgButton = computed(() => [
    "executor",
    "admin"
].includes(api.appInfo.role));
</script>

<style>
.requestAndNavigation {
  display: flex;
  justify-content: space-between;
  width: 60%;
}

.requestLogoButton {
  display: flex;
  align-items: center;
  background-color: rgba(28, 28, 28, 0);
  border: medium none;
  cursor: pointer;
  margin-top: 0 !important;
}

p {
  width: 65%;
  text-align: initial;
  font-size: 18px;
}

.el-header {
  --el-header-padding: 0 0px;
}
</style>
