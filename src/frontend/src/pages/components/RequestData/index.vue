<template>
    <div v-loading="loading">
        <HeaderRequestCard
            v-if="request !== null"
            :request="request"
            :can-save-form="userCapabilitiesV2.CanSaveForm"
            @save-change="saveChange"
            @confirm-delete="handleDelete" />
        <el-scrollbar
            v-if="request !== null"
            height="65vh">
            <el-row
                v-if="!loading"
                justify="space-between"
                :gutter="0">
                <el-col :span="7">
                    <div style="margin: 1em;">
                        <h4>
                            Контактные данные
                            <el-tooltip
                                v-if="request.creator"
                                effect="dark"
                                :content="`Заявка создана другим пользователем: ${request.creator.fio}`"
                                placement="top-start">
                                <el-icon
                                    color="#f78989"
                                    style="cursor: help;">
                                    <WarningFilled />
                                </el-icon>А
                            </el-tooltip>
                        </h4>
                        <div>
                            <TableUserRequisites
                                v-model:mobileNumber="request.mob_number"
                                v-model:officeNumber="request.office_number"
                                :user-name="request.customer.shortname"
                                :avatar="request.customer.avatar"
                                :is-comment="false"
                                :can-editing="userCapabilitiesV2.CanEditBucket" />
                        </div>
                        <div>
                            <h5 class="customerComment">
                                Комментарий заказчика
                            </h5>
                            <div v-if="userCapabilitiesV2.CanEditBucket">
                                <TableUserRequisites
                                    v-model:customerComment="request.customer_comment"
                                    :is-user-data="false"
                                    :is-comment="true"
                                    :user-name="request.customer.shortname"
                                    :can-editing="userCapabilitiesV2.CanEditBucket" />
                            </div>
                            <div v-else>
                                <el-input
                                    v-model="request.customer_comment"
                                    disabled
                                    resize="none"
                                    type="textarea" />
                            </div>
                        </div>
                    </div>
                    <div style="margin: 1em;">
                        <div v-if="showRequisitesTable && request.executor">
                            <h4>
                                Обработка заявки
                            </h4>
                            <div class="executorContactData">
                                <el-avatar
                                    shape="square"
                                    :size="120"
                                    :src="request.executor?.avatar" />
                                <div class="processingOrderExecutorInfo">
                                    <div class="userNameLine">
                                        <el-icon class="userIconInProcessingOrderExecutorInfo">
                                            <!-- конфликт имен -->
                                            <component :is="`user`" />
                                        </el-icon>
                                        <el-input
                                            class="none-shadow-input"
                                            disabled
                                            :model-value="request.ExecutorName" />
                                    </div>
                                    <div class="userPhoneLine">
                                        <el-icon class="phoneIconInProcessingOrderExecutorInfo">
                                            <phone />
                                        </el-icon>
                                        <el-input
                                            class="none-shadow-input"
                                            disabled
                                            :model-value="request.executor_mob_number" />
                                    </div>
                                </div>
                            </div>
                            <div v-if="userCapabilitiesV2.CanSeeReturnComment">
                                <div
                                    :style="{
                                        backgroundColor: colorsStatus[request.status.id],
                                    }"
                                    class="refusePostponeIssuedReturnContainer">
                                    <h5 class="refuseReasonTitle">
                                        Решение по заявке
                                    </h5>
                                    <textarea
                                        :style="{ width: 95 + '%' }"
                                        resize="none"
                                        type="textarea"
                                        disabled
                                        :value="request.return_comment" />
                                </div>
                            </div>
                            <div v-if="request.status.id === 5 && request.refused_reason.length">
                                <div
                                    :style="{
                                        backgroundColor: colorsStatus[request.status.id],
                                    }"
                                    class="refusePostponeIssuedReturnContainer">
                                    <h5 class="refuseReasonTitle">
                                        Решение по заявке
                                    </h5>
                                    <textarea
                                        id="refuseReasonMessage"
                                        :style="{ resize: 'none', width: 95 + '%' }"
                                        disabled
                                        :value="request.refused_reason" />
                                </div>
                            </div>
                            <div
                                v-if="request.status.id === 4 && request.deposition_reason.length">
                                <div
                                    :style="{
                                        backgroundColor: colorsStatus[request.status.id],
                                    }"
                                    class="refusePostponeIssuedReturnContainer">
                                    <h5 class="refuseReasonTitle">
                                        Решение по заявке
                                    </h5>
                                    <textarea
                                        id="postponedReasonMessage"
                                        :style="{
                                            resize: 'none',
                                            textAlign: 'left',
                                            width: 95 + '%',
                                        }"
                                        disabled
                                        :value="request.deposition_reason" />
                                    <h5 class="refuseReasonTitle">
                                        Дата, до которой заявка отложена
                                    </h5>
                                    <textarea
                                        id="postponedDataMessage"
                                        :style="{ resize: 'none', width: 95 + '%' }"
                                        disabled
                                        :value="request?.PostponedLabel" />
                                </div>
                            </div>
                            <div v-if="request.status.id === 6 && request.issued_comment.length">
                                <div
                                    :style="{
                                        backgroundColor: colorsStatus[request.status.id],
                                    }"
                                    class="refusePostponeIssuedReturnContainer">
                                    <h5 class="refuseReasonTitle">
                                        Решение по заявке
                                    </h5>
                                    <textarea
                                        id="issuedReasonMessage"
                                        :style="{ resize: 'none', width: 95 + '%' }"
                                        disabled
                                        :value="request.issued_comment" />
                                </div>
                            </div>
                            <div v-if="userCapabilitiesV2.CanSeeExecutorComment">
                                <h5 class="executorComment">
                                    Комментарий исполнителя
                                </h5>
                                <el-input
                                    v-model="request.executor_comment"
                                    class="commentExecutor"
                                    type="textarea"
                                    :disabled="!userCapabilitiesV2.CanСhangeExecutorComment"
                                    resize="none"
                                    placeholder=" Введите текст" />
                            </div>
                        </div>
                    </div>
                </el-col>
                <el-col :span="17">
                    <div style="margin: 1em;">
                        <h4>
                            Данные заказа: всего позиций
                            {{ request.bucket_size }}
                        </h4>
                        <div>
                            <div class="warehousePositionInRequest">
                                <TableWarehouseItems
                                    v-model="request.warehouse_items"
                                    :can-editing="userCapabilitiesV2.CanAddItem"
                                    :show-execute="userCapabilitiesV2.CanSeeResult"
                                    :disabled-execute="!userCapabilitiesV2.CanIssued" />
                                <WarehouseDialog
                                    v-if="request.IsDraft"
                                    v-model="request.warehouse_items"
                                    :can-editing="true" />
                            </div>
                        </div>
                        <ActionButtons
                            v-model:postpone-dialog-visible="postponeDialogVisible"
                            v-model:reject-dialog-visible="rejectDialogVisible"
                            v-model:issued-dialog-visible="issuedDialogVisible"
                            v-model:return-in-work-dialog-visible="returnInWorkDialogVisible"
                            :request="request"
                            :can-get-in-work="userCapabilitiesV2.CanGetInWork"
                            :can-add-item="userCapabilitiesV2.CanAddItem"
                            :can-issued="userCapabilitiesV2.CanIssued"
                            :can-return-in-work="userCapabilitiesV2.CanReturnInWork"
                            :disabled-can-create="disabledCanCreate"
                            @change-status="changeStatus" />
                    </div>
                </el-col>
            </el-row>
        </el-scrollbar>
    </div>
</template>

<script setup lang="ts">
import {
    inject,
    onBeforeUnmount,
    ref,
    computed,
    PropType,
    onMounted,
    watch
} from "vue";
import ServiceAPI from "@/api";
import { ItemsRequest, User, UserMode } from "@/api/models";
import WarehouseDialog from "../WarehouseDialog.vue";
import TableUserRequisites from "../TableUserRequisites.vue";
import TableWarehouseItems from "../TableWarehouseItems.vue";
import ActionButtons from "./ActionButtons.vue";
import HeaderRequestCard from "./HeaderRequestCard.vue";
import { ElNotification } from "element-plus";
import { h } from "vue";
const props = defineProps({
    requestID: { type: Number, required: true },
    userMode: {
        type: String as PropType<UserMode>,
        default: UserMode.CUSTOMER
    },
    canEditing: { type: Boolean, default: false }
});
const emit = defineEmits<{
    close: [value: null],
    change: [value: null]
}>();
const api: ServiceAPI = inject("api", new ServiceAPI()); // инстанс API
const request = ref<ItemsRequest | null>(null); // заявка
const executors = ref<User[]>([]); // список возможных исполнителей
const rejectDialogVisible = ref(false);
const postponeDialogVisible = ref(false);
const issuedDialogVisible = ref(false);
const returnInWorkDialogVisible = ref(false);
const loading = ref(false); // флаг загрузки
const emitChangeAndClose = () => {
    emit("change", null);
    toggleLoading();
};
const toggleLoading = () => (loading.value = !loading.value);
const catchErrorAlert = (reason: any) => alert(reason.response.data.error);
/** Получение заявки с API */
const fetchRequest = async () => {
    toggleLoading();
    request.value = null;
    await Promise.all([
        api.GetRequest(props.requestID),
        api.GetAvailableExecutors()
    ]).then(([
        ir,
        exs
    ]) => {
        request.value = ir;
        executors.value = exs;
    }).catch(catchErrorAlert).finally(toggleLoading);
};
onMounted(fetchRequest);
onBeforeUnmount(() => (request.value = null));
watch(() => props.requestID, fetchRequest);
/** сохранение изменений в заявке на API */
const saveChange = () => {
    if (request.value) {
        toggleLoading();
        api
            .ChangeRequest(request.value)
            .then(data => request.value = data)
            .catch(catchErrorAlert)
            .finally(emitChangeAndClose);
    }
    ElNotification({
        title: "",
        message: h("i", { style: "color: #67C23A" }, "Заявка сохранена"),
        type: "success"
    });
};
/** Удаление заявки API */
const handleDelete = async () => {
    if (request.value) {
        emit("close", null);
        await api
            .DeleteRequest(props.requestID)
            .catch(catchErrorAlert)
            .finally(() => emit("close", null));
    }
};

/** Изменение статуса заявки API */
const changeStatus = async (statusID: number) => {
    if (request.value) {
        // когда берем в работу (статус 3), то выставляем моб.номер текущего юзера, т.е. исполнитедя
        if (statusID === 3)
            request.value.executor_mob_number =
                api.appInfo.user?.userContact.innertlf || "";
        request.value.status.id = statusID;
        await api
            .ChangeRequest(request.value)
            .then((ir) => (request.value = ir))
            .catch(catchErrorAlert)
            .finally(() => emit("change", null));
        rejectDialogVisible.value = false;
        postponeDialogVisible.value = false;
        issuedDialogVisible.value = false;
        returnInWorkDialogVisible.value = false;
    }
};
/** ПРАВИЛА ВЗАИМОДЕЙСТВИЯ */
const userCapabilitiesV2 = computed(() =>
    ItemsRequest.GetCapabilitiesRules(
        props.userMode,
        api.appInfo.user ? api.appInfo.user.id : null,
        request.value
    )
);

const disabledCanCreate = computed(() => {
    if (!request.value) return true;
    if (
        rejectDialogVisible.value &&
        !request.value.refused &&
        !request.value.refused_reason
    ) {
        return true;
    }
    if (
        props.userMode === UserMode.CUSTOMER &&
        request.value.customer.id !== api.appInfo.user?.id
    ) {
        return true;
    }
    return false;
});

const colorsStatus = {
    0: "#FFFFFF",
    1: "#909399",
    2: "#409EFF",
    3: "#E6A23C",
    4: "#c3a6b3",
    5: "#F08080",
    6: "#67C23A"
};
/** скрытие блока "Обработка заявки" в не рабочем статусе для заказчика */
const showRequisitesTable = computed(() => {
    if (!request.value) return false;
    if (request.value.status.id <= 2) {
        if (
            props.userMode === UserMode.CUSTOMER ||
            props.userMode === UserMode.EXECUTOR ||
            props.userMode === UserMode.ADMIN
        ) {
            return false;
        }
    }
    return true;
});

/** колл-бэк для sse onmassege */
const sseCallBack = (ev:MessageEvent<string>) => {
    /** простая проверка что мы же являемся инициатором и обновление не требуется */
    if (loading.value === false) {
        if (ev.data === "wh") {
            fetchRequest().then(() => {
                ElNotification({
                    title: "",
                    duration: 1500,
                    showClose: false,
                    type: "info",
                    message: h("div", { style: "color: #3375b9; text-align: start;"}, "Каталог обновлен другим пользователем")
                });
            });
        }
    }
};
import { useSEE } from "@/utils";
useSEE(sseCallBack);
</script>
<style scoped>



.backIcon {
  font-size: 20px !important;
}

.selectInRequestIcon {
  font-size: 20px !important;
  cursor: pointer;
  color: #32cd32;
}


.executorContactData {
  display: flex;
  width: fit-content;
}

.orderInfo {
  width: 65%;
}

.customerComment,
.executorComment {
  padding-bottom: 1em;
}

.buttonGetInWork {
  display: flex;
  justify-content: flex-end;
  margin-top: 2rem;
}

.buttonReturnInWork {
  display: flex;
  justify-content: flex-end;
  margin: 5% 10% 0% 80%;
}

.refuseReasonTitle {
  text-align: left;
  font-size: 14px;
}

.processingOrderExecutorInfo {
  display: flex;
  flex-direction: column;
  padding-left: 2%;
  width: 75%;
}

.userNameLine,
.userPhoneLine {
  display: flex;
  align-items: center;
  margin-bottom: 7%;
  font-size: 15px;
  color: #606266;
}

.userIconInProcessingOrderExecutorInfo,
.phoneIconInProcessingOrderExecutorInfo {
  font-size: 25px !important;
  color: #606266 !important;
}

.sendButtonInModalPostponed {
  margin-left: 80%;
}



.inputRefusedReason,
.inputDepositionReason,
.inputIssuedComment,
.inputReturnComment {
  width: 90%;
  border: 1px solid #e4e7ed;
  border-radius: 5px;
}



.refusePostponeIssuedReturnContainer {
  padding: 2%;
  margin-top: 7%;
  border-radius: 5px;
}

.commentExecutor {
  font-size: 16px;
}
</style>
