<template>
    <div class="action-buttons">
        <el-button
            v-if="canGetInWork"
            id="getInWorkButton"
            type="success"
            plain
            @click="emit('changeStatus', 3)">
            Взять в работу
        </el-button>
        <el-popconfirm
            v-if="canAddItem"
            :width="180"
            confirm-button-text="Да"
            cancel-button-text="Нет"
            title="Отправить заявку?"
            @confirm="emit('changeStatus', 2)">
            <template #reference>
                <el-button
                    type="success"
                    :disabled="disabledIfEmpty"
                    plain>
                    Отправить заявку
                </el-button>
            </template>
        </el-popconfirm>
        <div v-if="canIssued">
            <DialogWrapper
                :dialog-visible="refrejectDialogVisible"
                is-default
                dialog-title="Решение по заявке"
                button-title="Отказать"
                button-type="danger"
                @update:dialog-visible="(v) => emit('update:rejectDialogVisible', v)">
                <el-form
                    :rules="formRules"
                    :model="request">
                    <div>
                        <p>
                            <span style="color: red">*</span>
                            Причина отказа
                        </p>
                    </div>
                    <el-form-item prop="refused_reason">
                        <el-input
                            v-model="refRequest.refused_reason"
                            class="inputRefusedReason"
                            placeholder="Введите текст"
                            autocomplete="off"
                            type="textarea"
                            :rows="3"
                            resize="none" />
                    </el-form-item>
                    <div style="text-align: end;">
                        <el-popconfirm
                            :width="300"
                            confirm-button-text="Да"
                            cancel-button-text="Нет"
                            title="Перевести заявку на статус `Отказано?`"
                            @confirm="emit('changeStatus', 5)">
                            <template #reference>
                                <el-button
                                    :disabled="disabledCanCreate"
                                    type="danger"
                                    plain>
                                    Подтвердить отказ
                                </el-button>
                            </template>
                        </el-popconfirm>
                    </div>
                </el-form>
            </DialogWrapper>
        </div>
        <div v-if="canIssued">
            <DialogWrapper
                :dialog-visible="postponeDialogVisible"
                is-default
                dialog-title="Решение по заявке"
                button-title="Отложить"
                button-type="warning"
                @update:dialog-visible="(v) => emit('update:postponeDialogVisible', v)">
                <el-form
                    :rules="formRules"
                    :model="request">
                    <div>
                        <p>
                            <span style="color: red">*</span>
                            Подробный комментарий по заявке
                        </p>
                    </div>
                    <el-form-item prop="deposition_reason">
                        <el-input
                            v-model="refRequest.deposition_reason"
                            class="inputDepositionReason"
                            placeholder="Введите текст"
                            autocomplete="off"
                            type="textarea"
                            :rows="3"
                            resize="none" />
                    </el-form-item>
                    <div>
                        <p>
                            <span style="color: red">*</span>
                            Дата, до которой заявка отложена
                        </p>
                    </div>
                    <el-form-item prop="Postponed">
                        <el-date-picker
                            v-model="refRequest.Postponed"
                            class="dateDepositionReason"
                            :disabled-date="checkMinDate"
                            type="date"
                            format="DD.MM.YYYY" />
                    </el-form-item>
                    <div style="text-align: end;">
                        <el-button
                            id="postponeButtonModal"
                            :disabled="disableCanPostpone"
                            plain
                            type="warning"
                            @click="emit('changeStatus', 4)">
                            Отложить заявку
                        </el-button>
                    </div>
                </el-form>
            </DialogWrapper>
        </div>
        <div v-if="canIssued">
            <DialogWrapper
                :dialog-visible="refissuedDialogVisible"
                is-default
                dialog-title="Решение по заявке"
                button-title="Выдать"
                button-type="success"
                @update:dialog-visible="(v) => emit('update:issuedDialogVisible', v)">
                <template #button>
                    <el-button
                        id="statusButton"
                        plain
                        :disabled="disableCanIssue"
                        type="success"
                        @click="emit('update:issuedDialogVisible', !refissuedDialogVisible)">
                        Выдать
                    </el-button>
                </template>
                <div :style="{ height: 28 + 'vh' }">
                    <el-form
                        :rules="formRules"
                        :model="refRequest">
                        <div>
                            <p>
                                <span style="color: red">*</span>
                                Подробный комментарий по заявке
                            </p>
                        </div>
                        <el-form-item prop="issued_comment">
                            <el-input
                                v-model="refRequest.issued_comment"
                                class="inputIssuedComment"
                                placeholder="Введите текст"
                                autocomplete="off"
                                type="textarea"
                                resize="none"
                                :rows="3" />
                        </el-form-item>
                        <div style="text-align: end;">
                            <el-popconfirm
                                :width="300"
                                confirm-button-text="Да"
                                cancel-button-text="Нет"
                                title="Перевести заявку на статус `Выдано?`"
                                @confirm="emit('changeStatus', 6)">
                                <template #reference>
                                    <el-button
                                        :disabled="disableConfirmIssue"
                                        type="success"
                                        plain>
                                        Подтвердить выдачу
                                    </el-button>
                                </template>
                            </el-popconfirm>
                        </div>
                    </el-form>
                </div>
            </DialogWrapper>
        </div>
        <div v-if="canReturnInWork">
            <DialogWrapper
                :dialog-visible="refreturnInWorkDialogVisible"
                is-default
                dialog-title="Решение по заявке"
                button-title="Вернуть в работу"
                button-type="success"
                @update:dialog-visible="(v) => emit('update:returnInWorkDialogVisible', v)">
                <div :style="{ height: 28 + 'vh' }">
                    <el-form
                        :rules="formRules"
                        :model="refRequest">
                        <div>
                            <p>
                                <span style="color: red">*</span>
                                Причина возврата
                            </p>
                        </div>
                        <el-form-item prop="return_comment">
                            <el-input
                                v-model="refRequest.return_comment"
                                class="inputReturnComment"
                                placeholder="Введите текст"
                                autosize
                                type="text" />
                        </el-form-item>
                        <div style="text-align: end;">
                            <el-popconfirm
                                :width="380"
                                confirm-button-text="Да"
                                cancel-button-text="Нет"
                                title="Вы уверены, что хотите вернуть заявку в работу?"
                                @confirm="emit('changeStatus', 3)">
                                <template #reference>
                                    <el-button
                                        :disabled="disableCanReturnInWork"
                                        class="issue"
                                        type="success"
                                        plain>
                                        Отправить
                                    </el-button>
                                </template>
                            </el-popconfirm>
                        </div>
                    </el-form>
                </div>
            </DialogWrapper>
        </div>
    </div>
</template>

<script setup lang="ts">
import DialogWrapper from "../common/DialogWrapper.vue";
import dayjs from "dayjs";
import { reactive, PropType, toRef, computed } from "vue";
import { ItemsRequest } from "@/api/models";
const props = defineProps({
    request: {
        type: Object as PropType<ItemsRequest>,
        required: true
    },
    canGetInWork: {
        type: Boolean,
        required: true
    },
    canAddItem: {
        type: Boolean,
        required: true
    },
    canIssued: {
        type: Boolean,
        required: true
    },
    canReturnInWork: {
        type: Boolean,
        required: true
    },
    disabledCanCreate: {
        type: Boolean,
        required: true
    },
    rejectDialogVisible: {
        type: Boolean,
        required: true
    },
    postponeDialogVisible: {
        type: Boolean,
        required: true
    },
    issuedDialogVisible: {
        type: Boolean,
        required: true
    },
    returnInWorkDialogVisible: {
        type: Boolean,
        required: true
    }
});

const emit = defineEmits<{
    "changeStatus": [statusID: number],
    "update:rejectDialogVisible": [visible: boolean],
    "update:postponeDialogVisible": [visible: boolean],
    "update:issuedDialogVisible": [visible: boolean],
    "update:returnInWorkDialogVisible": [visible: boolean]
}>();


const refRequest = toRef(props, "request");
const minDatePostponed = dayjs().startOf("day").toDate(); // минимальная дата до которой можно отложить заявку
const checkMinDate = (date: Date) => minDatePostponed >= date; // коллбэк для календаря, чтобы дизеблить даты

const refrejectDialogVisible = toRef(props, "rejectDialogVisible");
const refissuedDialogVisible = toRef(props, "issuedDialogVisible");
const refreturnInWorkDialogVisible = toRef(props, "returnInWorkDialogVisible");

/** валидация полей */
const validateRefusedReason = (rule: any, value: string, callback: any) => {
    if (!refRequest.value.refused && value.trim() === "") {
        callback(new Error("поле обязательно к заполнению"));
        return false;
    } else {
        return true;
    }
};
const validateDepositionReason = (_: any, value: string, callback: any) => {
    if (!refRequest.value.postponed && value.trim() === "") {
        callback(new Error("поле обязательно к заполнению"));
        return false;
    } else {
        return true;
    }
};
const validateIssuedComment = (rule: any, value: string, callback: any) => {
    if (value.trim() === "") {
        callback(new Error("поле обязательно к заполнению"));
        return false;
    } else {
        return true;
    }
};
const validateReturnComment = (rule: any, value: string, callback: any) => {
    if (value.trim() === "") {
        callback(new Error("поле обязательно к заполнению"));
        return false;
    } else {
        return true;
    }
};
const formRules = reactive({
    refused_reason: [
        {
            required: true,
            validator: validateRefusedReason,
            trigger: [
                "blur",
                "change"
            ]
        }
    ],
    deposition_reason: [
        {
            required: true,
            validator: validateDepositionReason,
            trigger: [
                "blur",
                "change"
            ]
        }
    ],
    Postponed: [
        {
            required: true,
            validator: (_: any, value: Date | null, callback: any) => {
                if (value == null) {
                    callback(new Error("дата обязательна к заполнению"));
                    return false;
                } else {
                    return true;
                }
            },
            trigger: [
                "blur",
                "change"
            ]
        }
    ],
    issued_comment: [
        {
            required: true,
            validator: validateIssuedComment,
            trigger: [
                "blur",
                "change"
            ]
        }
    ],
    return_comment: [
        {
            required: true,
            validator: validateReturnComment,
            trigger: [
                "blur",
                "change"
            ]
        }
    ]
});


/** для возможности выдать нужно обязательно нажать галочу и указать кол-во больше 1 хотябы для одной позиции */
const disableCanIssue = computed(() => {
    return !props.request.warehouse_items.some(wi => wi.quantity_issued > 0 && wi.issued === true);
});
/** комментарий для выдачи должен быть обязательно */
const disableConfirmIssue = computed(() => props.request.issued_comment.trim() === "");
/** проверка условий заявки */
const disabledIfEmpty = computed(() => {
    if (props.request.warehouse_items.length === 0)
        return true;
    return !props.request.warehouse_items.every(
        (item) => item.id !== null && item.quantity > 0 && item.RemainWithReserve >= item.quantity
    );
});
const disableCanPostpone = computed(() => {
    if (!props.request?.deposition_reason || !props.request.postponed) {
        return true;
    }
    return false;
});


const disableCanReturnInWork = computed(() => {
    if (!props.request.return_comment) {
        return true;
    }
    return false;
});
</script>

<style scoped>
.action-buttons {
  display: flex;
  justify-content:end;
  margin-top: 1em;
}
.action-buttons > div {
    margin-left: 0.25em;
    margin-right: 0.25em;
}
.dateDepositionReason {
  border: 1px solid #e4e7ed;
  height: 32px;
  border-radius: 5px;
  width: 30%;
}
</style>
