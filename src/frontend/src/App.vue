<template>
    <div
        v-if="authorized && !loading">
        <router-view
            v-slot="{ Component }">
            <HeaderNav>
                <RequestDialog
                    v-model="statusRequestDialog"
                    :is-default="false"
                    :is-success="false"
                    :is-request="true"
                    @add-request="refreshTableCallback" />
            </HeaderNav>
            <component
                :is="Component"
                @refresh-func="refreshTable"
                @open-dialog="openRequestDialog" />
        </router-view>
    </div>
    <div
        v-if="!authorized && !loading">
        {{ error }}
    </div>
</template>

<script setup lang="ts">
/** Данную часть кода всю советую оставить, т.к. она отвечает ТОЛЬКО за авторизацию пользователя */
import ServiceAPI from "@/api";
import { ref, reactive, provide } from "vue";
import { AxiosResponse } from "axios";
import HeaderNav from "@/pages/components/HeaderNav.vue";
import RequestDialog from "@/pages/components/RequestDialog.vue";

/* класс API с методами получения данных с бэка */
const api = reactive(new ServiceAPI());
const authorized = ref(false); // флаг авторизации - ожидает ответа от бэка
const loading = ref(true); // флаг загрузки, частично дублирует ожидаение авторизации
const error = ref(); // сюда кладем ошибку, если придет с бэка
const onError = (response: AxiosResponse) => {
    // если статус 401, то 99% пользователь открыл окно не внутри мегаплана и не авторизован
    // просто открываем ему окно сразу на страницу приложения и не паримся
    if (response.status === 401) {
        const applicationPageURL = `${response.data.megaplanDomain}/application/page/${response.data.appUUID}`;
        const w = window.open(applicationPageURL);
        if (w) window.close();
    } else {
        error.value = response.data.error;
    }
};
/* инициализация приложения, авторизация пользователя мегаплана */
api
    .init()
    .then((isauth) => (authorized.value = isauth))
    .catch((err) => {
        if (err.response) onError(err.response);
        else error.value = err;
    })
    .finally(() => {
        loading.value = false;
    });
provide("api", api);
/**
 * refreshTableCallback - тут лежит валидная версия функции обновления таблицы у которой уже есть свой контекст внутри своего компонента
 * refreshTable - это просто функция которая принимает emit с валидной функцией
 *
 * Далее для компонента RequestDialog устанавливается коллбэк на emit addRequest как раз эта функция из компонента RequestsPage.vue
 */
const refreshTableCallback = ref<(...args: any[]) => any>(()=>{});
const refreshTable = (f: (...args: any[]) => any) => refreshTableCallback.value = f;

/** меняем состояние внутри компонента для отображения модалки */
const statusRequestDialog = ref(false);
const openRequestDialog = (value: boolean) => statusRequestDialog.value = value;
</script>
<style>
body {
  background-color: #ffffff;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen,
    Ubuntu, Cantarell, "Open Sans", "Helvetica Neue", sans-serif;
}
th > div.cell {
  word-break: inherit !important;
  text-overflow: initial !important;
}
td > div.cell {
  word-break: break-word !important;
  text-overflow: initial !important;
}
h4,
h5,
h6 {
  margin: 0.25em 0;
}
.requisites-table {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
}

.requisites-table-cell {
  border-bottom: 1px solid #ebeef5;
  padding: 0.5em;
}
.requisites-table-cell > .el-form-item {
  margin-bottom: 0 !important;
}
.requisites-table-row > td:first-child {
  /* border-right: 1px solid #ebeef5; */
  width: 40%;
}
.requisites-table-row > td:last-child {
  width: 60%;
}
</style>
