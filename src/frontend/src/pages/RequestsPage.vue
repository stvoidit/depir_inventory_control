<template>
    <el-main>
        <el-row
            justify="space-between"
            :gutter="colsSpanSize.gutter">
            <el-col :span="colsSpanSize.filters">
                <el-icon
                    class="operation"
                    @click="hideStatuses">
                    <operation />
                </el-icon>
                <div class="statusesConrainer">
                    <StatusesFilter
                        v-model="checkedStatuses"
                        :show-statuses="showStatuses"
                        :requests-num="calculateRequests" />
                    <ExecutorsFilter
                        v-if="!userCapabilities.canCreate"
                        v-model="checkedExecutors"
                        :show-executors="showExecutors"
                        :options="executorsOptions" />
                </div>
            </el-col>
            <el-col :span="colsSpanSize.list">
                <el-input
                    id="searchRequestCards"
                    v-model="searchText"
                    placeholder="Поиск"
                    :clearable="true">
                    <template #prefix>
                        <el-icon class="el-input__icon">
                            <search />
                        </el-icon>
                    </template>
                </el-input>
                <RequestCardsList
                    v-loading="loading"
                    :disable-scroll="disableScroll"
                    :list-data="computedDataLazy"
                    :current-i-d="currentRequest"
                    @load-more="loadMore"
                    @change-card="(reqID) => currentRequest = reqID" />
            </el-col>
            <el-col :span="colsSpanSize.card">
                <div class="openedRequestCard">
                    <div
                        v-if="!currentRequest"
                        class="noSelectCard">
                        <img src="/request.jpg" />
                        <h4 class="textOnImg">
                            Выберите карточку заявки
                        </h4>
                    </div>
                    <div
                        v-else
                        class="bigCardArea">
                        <RequestData
                            :request-i-d="currentRequest"
                            :user-mode="userMode"
                            @changed="refresh"
                            @close="onCloseRequest" />
                    </div>
                </div>
            </el-col>
        </el-row>
    </el-main>
</template>

<script setup lang="ts">
import { ElNotification } from "element-plus";
import { ItemsRequest, User, UserMode } from "@/api/models";
import { inject, onMounted, ref, computed, watch, nextTick, h } from "vue";
import ServiceAPI from "@/api";
import { useUserMode } from "@/utils";
import StatusesFilter from "./components/StatusesFilter.vue"; // Фильтр статусов
import ExecutorsFilter from "./components/ExecutorsFilter.vue"; // Фильтр исполнителей
import RequestData from "./components/RequestData/index.vue"; // Заявка
import RequestCardsList from "./components/RequestCardsList.vue";
import { useRoute } from "vue-router";

const emit = defineEmits(["refreshFunc"]);
const api: ServiceAPI = inject("api", new ServiceAPI());
const loading = ref(false); // флаг загрузки данных
const { userMode, userCapabilities } = useUserMode(api); // инстанс API
const tableData = ref<ItemsRequest[]>([]);
const refresh = async () => {
    loading.value = !loading.value;
    await api.SelectItemsRequests()
        .then((data) => tableData.value = data)
        .catch(catchErrorAlert)
        .finally(() => (loading.value = !loading.value));
};
const searchText = ref("");
const currentRoute = useRoute();

// просто функция которая меняет флаг загрузки, удобно
const catchErrorAlert = (reason: any) => alert(reason.response.data.error); //Просто функция для колбэка, выкидываем alert для юзера с ошибкой от бэка.

/** Тут лежит ID заявки на которую кликает пользователь.
 * Когда пользователя кликает по элементу заявки, то сюда помещается ID и отрисовывается карточка заявки.
 */
const currentRequest = ref<number | null>(null);
// /** Функция для удаления заявки.*/
// const handleDelete = (requestID: number) =>
//     api.DeleteRequest(requestID).then(refresh).catch(catchErrorAlert);

/** Для того чтобы динамически рулить открытием заявок с разным ID значение текущей страницы хранится в хэше, а не параметре.
 * Это позволяет кидать ссылку на заявку и сразу же открывается нужная заявка.
 * При встраивании не видно, отображается только на своем домене.
 * Вызывается внутри onMounted (когда компонент монтируется).*/
const parseHashID = () => {
    if (!location.hash.length) return;
    else currentRequest.value = parseInt(location.hash.replace("#", ""));
};
/** Жизненный хук внутри которого вызываем получение списка заявок + чекаем ID в хэше */
onMounted(() => {
    refresh();
    parseHashID();
    emit("refreshFunc", refresh);
});

/** из-за того что на странице /requests не видно изменения ID при создании, то следим на хэшем */
watch(() => currentRoute.hash, parseHashID);

/** Функция которая вызывается при закрытии текущей заявки из открытого состояния.
 * Просто сбрасывает ID текущей заявки (открытой) + удаляет хэш URL.
 */
const onCloseRequest = () => {
    currentRequest.value = null;
    location.hash = "";
};
/** Фильтры*/
const checkedStatuses = ref<number[]>([]); // Список ID выбранных статусов в фильтре
const checkedExecutors = ref<number[]>([]); // Список ID выбранных исполнителей в фильтре.

const executorsOptions = computed(() => {
    const set: Map<number, User> = new Map();
    for (const r of tableData.value) {
        if (!r.executor) continue;
        if (!set.has(r.executor.id)) set.set(r.executor.id, r.executor);
    }
    return Array.from(set.values()).sort((a, b) =>
        a.shortname < b.shortname ? -1 : 1
    );
});

/** Функция-колбэк. Фильтрует список заявок по условиям */
const tableFilter = (row: ItemsRequest) => {
    let statusOK = true;
    let executorOK = true;
    let ownerOK = true;

    /** фильтрация по статусам */
    if (checkedStatuses.value.length) {
        statusOK = checkedStatuses.value.includes(row.status.id);
    }

    /** фильтрация по исполнителям */
    if (checkedExecutors.value.length > 0) {
        if (row.executor !== null) {
            executorOK = checkedExecutors.value.includes(row.executor.id);
        } else {
            executorOK = false;
        }
    }

    /** фильтрация в режиме заказчика - только свои */
    if (userMode.value === UserMode.CUSTOMER) {
        ownerOK = row.customer.id === api.appInfo.user?.id;
    }

    return statusOK && executorOK && ownerOK;
};

/** фильтр заявок по текущему заказчику */
const filteredByCustomer = (data: Array<ItemsRequest>) => {
    return userMode.value === UserMode.CUSTOMER
        ? data.filter((request) => request.customer.id == api.appInfo.user?.id)
        : data;
};

/** то уже перерасчитанный список заявок, который и идет в шаблон. Применяет в колбэке фильтр. */
const computedTableData = computed(() => {
    const cleanedText = searchText.value.trim().toLowerCase();
    const sortedData = filteredByCustomer(tableData.value);
    const tableDataFilteredByStatus = sortedData.filter(tableFilter);
    if (!cleanedText.length) {
        return tableDataFilteredByStatus;
    }
    return tableDataFilteredByStatus.filter((wi) => {
        return (
            wi.customer.fio.toLowerCase().includes(cleanedText) ||
            wi.mob_number.toLowerCase().includes(cleanedText) ||
            wi.office_number.toLowerCase().includes(cleanedText) ||
            wi.status.label.toLowerCase().includes(cleanedText) ||
            wi.executor?.fio.toLowerCase().includes(cleanedText) ||
            wi.id === Number(cleanedText) ||
            wi.journal[wi.journal.length - 1].Changed.includes(cleanedText)
        );
    });
});

function saveToLocalStorage(key: string, data: any) {
    if (window.localStorage) {
        window.localStorage.setItem(key, JSON.stringify(data));
    }
}
function loadFromLocalStorage(key: string) {
    if (window.localStorage) {
        const value = window.localStorage.getItem(key);
        return value ? JSON.parse(value) : undefined;
    }
    return undefined;
}
const showStatuses = ref(true);
const showExecutors = ref(true);
onMounted(() => {
    const saveParams = loadFromLocalStorage("statusFilter");
    if (saveParams) {
        showStatuses.value = saveParams["showStatuses"];
        showExecutors.value = saveParams["showExecutors"];
    }
});
/** сворачивание левой панели фильтров */
const hideStatuses = () => {
    showStatuses.value = !showStatuses.value;
    showExecutors.value = !showExecutors.value;
    saveToLocalStorage("statusFilter", {
        "showStatuses": showStatuses.value,
        "showExecutors": showExecutors.value
    });

};
const widthStatusesBar = computed(() => showStatuses.value ? "100%" : "fit-content");
const colsSpanSize = computed(() => ({
    gutter: showStatuses.value ? 10 : 0,
    filters: showStatuses.value ? 3 : null,
    list: showStatuses.value ? 6 : 6,
    card: showStatuses.value ? 15 : 17
}));

/** Подсчёт количества заявок по статусам */
const calculateRequests = computed(() => {
    let requests = filteredByCustomer(tableData.value) ?? [];
    if (checkedExecutors.value.length) {
        requests = requests.filter((el) =>
            checkedExecutors.value.includes(el?.executor?.id || 0)
        );
    }

    const hash = { 0: 0 };
    for (let i = 0; i < requests.length; i++) {
        if (hash[requests[i].status.id]) {
            hash[requests[i].status.id] += 1;
        } else {
            hash[requests[i].status.id] = 1;
        }
        hash[0] += 1;
    }
    return hash;
});
/** infinite-scroll */
const page = ref(1);
const limit = 10;
const disableScroll = computed(() => computedDataLazy.value.length >= computedTableData.value.length);
const loadMore = () => page.value++;
const computedDataLazy = computed(() => {
    const end = page.value * limit;
    return computedTableData.value.slice(0, end);
});

const sseCallBack = (ev: MessageEvent<string>) => {
    const [
        entity,
        event,
        id
    ] = ev.data.split("::");
    // eslint-disable-next-line no-console
    console.info(entity, event, id);
    let reqID = 0;
    if (id) reqID = parseInt(id);
    const oldReqID = currentRequest.value;
    if(reqID === currentRequest.value) currentRequest.value = null;
    nextTick(() => {
        if (entity === "req" && event === "update") {
            ElNotification({
                title: "",
                duration: 1500,
                showClose: false,
                type: "info",
                message: h("div", { style: "color: #3375b9; text-align: start;"}, `Заявка №${reqID} обновлена`)
            });
            currentRequest.value = oldReqID;
            refresh();
        }
        if (entity === "req" && event === "create") {
            ElNotification({
                title: "",
                duration: 1500,
                showClose: false,
                type: "info",
                message: h("div", { style: "color: #3375b9; text-align: start;"}, `Заявка №${reqID} добавлена`)
            });
            refresh();
        }
    });
};
import { useSEE } from "@/utils";
useSEE(sseCallBack);
</script>

<style scoped>
.filteredStatusArea {
  display: flex;
  flex-direction: column;
  max-width: 12%;
}

.statusesConrainer {
  box-shadow: 1px 3px 5px grey;
  border-radius: 1px;
  width: v-bind(widthStatusesBar);
}

/* .requestCardsList {
  padding: 0;
  height: 50vh;
  list-style: none;
} */

.loupeInRequests {
  font-size: 25px !important;
}

.operation {
  font-size: 25px !important;
  cursor: pointer;
}

.loupeInRequests {
  font-size: 20px !important;
}

.bigCardArea {
  box-shadow: 1px 3px 5px grey;
}

.openedRequestCard {
  width: 100%;
  /* height: 30vh; */
}

.noSelectCard {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.textOnImg {
  font-size: 20px;
  color: #909399;
  padding-top: 7%;
}

.pointer-row {
  cursor: pointer;
}
</style>
