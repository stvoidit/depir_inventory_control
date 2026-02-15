<template>
    <div>
        <DialogWrapper
            v-model:dialog-visible="vmodelVisible"
            :is-request="true"
            button-title="Cоздать заявку"
            :is-default="isDefault"
            :is-success="isSuccess"
            style="margin-left: 0em">
            <el-scrollbar height="44vh">
                <div style="margin-right: 2em; padding-bottom: 1em">
                    <el-row>
                        <el-col>
                            <h4 class="contactDataTitle">
                                Контактные данные:
                            </h4>
                            <TableUserRequisites
                                v-model:mobileNumber="form.mob_number"
                                v-model:officeNumber="form.office_number"
                                :user-name="form.username"
                                :avatar="form.avatar"
                                :is-comment="false"
                                :can-editing="true" />
                            <div>
                                <div style="margin-bottom: 0.5em;">
                                    Сделать заказ от:
                                </div>
                                <el-select
                                    v-if="[UserMode.ADMIN, UserMode.EXECUTOR].includes(api.appInfo.role)"
                                    v-model="selectedUser"
                                    style="width: 35%"
                                    value-key="id"
                                    filterable
                                    remote
                                    :remote-method="searchUser"
                                    clearable
                                    :loading="loading"
                                    loading-text="поиск..."
                                    placeholder="Поиск пользователя"
                                    @change="selectUser">
                                    <el-option
                                        v-for="item in userOptions"
                                        :key="item.id"
                                        :label="item.fio"
                                        :value="item" />
                                </el-select>
                            </div>
                        </el-col>
                    </el-row>
                    <br />
                    <el-row>
                        <h4 class="contactDataTitle">
                            Данные заказа:
                        </h4>
                        <el-col>
                            <TableWarehouseItems
                                v-model="form.warehouse_items"
                                :can-editing="true"
                                :show-execute="false"
                                :disabled-execute="true" />
                            <WarehouseDialog
                                v-model="form.warehouse_items"
                                :can-editing="true" />
                        </el-col>
                    </el-row>
                    <br />
                    <el-row>
                        <el-row>
                            <el-col>
                                <h4 class="contactDataTitleThird">
                                    Комментарий заказчика:
                                    <el-tooltip
                                        class="box-item"
                                        effect="light"
                                        content="Необязательное поле"
                                        placement="right">
                                        <el-icon class="questionIconInNewRequest">
                                            <question-filled />
                                        </el-icon>
                                    </el-tooltip>
                                </h4>
                                <TableUserRequisites
                                    v-model:customerComment="form.customer_comment"
                                    :is-user-data="false"
                                    :is-comment="true"
                                    :user-name="form.username"
                                    :can-editing="true" />
                            </el-col>
                        </el-row>
                    </el-row>
                </div>
            </el-scrollbar>
            <div class="buttonsRequestModal">
                <el-button
                    id="saveButtonNewRequest"
                    type="warning"
                    plain
                    :disabled="disabledCanCreate"
                    @click="() => createRequest(1)">
                    Сохранить
                </el-button>
                <el-popconfirm
                    :width="200"
                    confirm-button-text="Да"
                    cancel-button-text="Нет"
                    title="Отправить заявку?"
                    @confirm="withNotify">
                    <template #reference>
                        <el-button
                            id="sendButtonNewRequest"
                            type="success"
                            plain
                            :disabled="disabledCanCreate">
                            Отправить
                        </el-button>
                    </template>
                </el-popconfirm>
            </div>
        </DialogWrapper>
    </div>
</template>

<script setup lang="ts">
import { ref, reactive, inject, computed } from "vue";
import { WarehouseItem, UserMode } from "@/api/models";
import WarehouseDialog from "./WarehouseDialog.vue";
import ServiceAPI from "@/api";
import TableUserRequisites from "./TableUserRequisites.vue";
import DialogWrapper from "./common/DialogWrapper.vue";
import TableWarehouseItems from "./TableWarehouseItems.vue";
import { ElNotification } from "element-plus";
import { h } from "vue";

interface CustomerUser {
    id: number;
    fio: string;
    shortname: string;
    avatar: string | null;
    contacts: {
        office: string;
        innertlf: string;
    }
}

/** Компонент модального окна для НОВОЙ заявки */
const props = defineProps({
    modelValue: { type: Boolean, default: false},
    isDefault: { type: Boolean, default: true },
    canEditing: { type: Boolean, default: false },
    isSuccess: { type: Boolean, default: true }
});
const emit = defineEmits([
    "addRequest",
    "update:modelValue"
]);

const api: ServiceAPI = inject("api", new ServiceAPI()); // инстанс API
const dialogVisible = ref(false);
const vmodelVisible = computed({
    get: () => props.modelValue,
    set: (value: boolean) => {
        dialogVisible.value = value;
        emit("update:modelValue", value);
    }
});
const loading = ref(false);
const selectedUser = ref<CustomerUser|null>(null);
const userOptions = ref<CustomerUser[]>([]);
const searchUser = async (q: string) => {
    if (q.trim().length) {
        try {
            loading.value = true;
            const params = new URLSearchParams({ q });
            const response = await fetch(`/api/search_user?${params}`);
            const body = await response.json();
            body.forEach(u => {
                if (u.avatar) u.avatar = `${api.appInfo.megaplanDomain}${u.avatar.replace("/attach", "/200x200/attach")}`;
            });
            userOptions.value = body;
        } catch (error) {
            alert(error);
        } finally {
            loading.value = false;
        }
    } else {
        userOptions.value = [];
    }
};
const selectUser = (u: CustomerUser) => {
    if (u) {
        form.username = u.shortname;
        form.mob_number = u.contacts.innertlf;
        form.office_number = u.contacts.office;
        form.avatar = u.avatar ?? "";
        form.customer = {id:u.id};
    } else {
        form.avatar = api.avatar ? api.avatar : "";
        form.username = api.appInfo.user ? api.appInfo.user.name : "";
        form.mob_number = api.appInfo.user ? api.appInfo.user.userContact.innertlf : "";
        form.office_number = api.appInfo.user
            ? api.appInfo.user.userContact.office
            : "";
        form.customer = null;
    }
};

const withNotify = async () => {
    await createRequest(2);
    ElNotification({
        title: "",
        message: h("i", { style: "color: #67C23A" }, "Заявка отправлена"),
        type: "success"
    });
};

/** реактивный объект для формы */
const form: {
    avatar: string;
    username: string;
    mob_number: string;
    office_number: string;
    status: { id: number };
    customer_comment: string;
    warehouse_items: Array<WarehouseItem>;
    customer: any;
} = reactive({
    avatar: api.avatar ? api.avatar : "",
    username: api.appInfo.user ? api.appInfo.user.name : "",
    mob_number: api.appInfo.user ? api.appInfo.user.userContact.innertlf : "",
    office_number: api.appInfo.user
        ? api.appInfo.user.userContact.office
        : "",
    status: { id: 1 },
    customer_comment: "",
    warehouse_items: [],
    customer: null
});

function resetForm() {
    form.avatar= api.avatar ? api.avatar : "",
    form.username=api.appInfo.user ? api.appInfo.user.name : "",
    form.mob_number=api.appInfo.user ? api.appInfo.user.userContact.innertlf : "",
    form.office_number= api.appInfo.user
        ? api.appInfo.user.userContact.office
        : "",
    form.status= { id: 1 },
    form.customer_comment= "",
    form.warehouse_items= [],
    form.customer = null;
    selectedUser.value = null;
}

const createRequest = async (statusID: number) => {
    form.status.id = statusID;
    api.CreateRequest(form).then(({ data }) => {
        handleClose();
        if (statusID === 1 || statusID === 2) {
            emit("addRequest", data);
            window.location.href = `/requests#${data}`;
        }
    });
};
const handleClose = () => {
    resetForm();
    dialogVisible.value = false;
    emit("update:modelValue", false);
};
/** простенькая валидация формы, может ли юзер создать и все ли правильно заполнено */
const disabledCanCreate = computed(() => {
    if (form.warehouse_items.length === 0)
        return true;
    const arrWItems = form.warehouse_items.every((item) => item.id !== null && item.quantity > 0);
    const phone = form.mob_number.trim().length;
    const cabinet = form.office_number.trim().length;
    return !arrWItems || !cabinet || !phone;
});
</script>

<style>
.questionIconInNewRequest {
  font-size: 20px !important;
}

.contactDataTitle,
.contactDataTitleSecond,
.contactDataTitleThird {
  color: #303133;
  text-align: left;
}

.contactDataTitle {
  font-size: 20px;
}

.contactDataTitleSecond {
  font-size: 16px;
  display: flex;
  align-items: center;
  margin-bottom: 2%;
  margin-top: 1%;
}

.contactDataTitleThird {
  font-size: 14px;
  margin-bottom: 7%;
  margin-top: 5%;
  display: flex;
  align-items: center;
}

.box-item {
  font-size: 14px;
}

.buttonsRequestModal {
  display: flex;
  justify-content: flex-end;
  align-items: center;
}

.el-dialog__header {
  text-align: center;
}

.el-dialog__title {
  font-size: 24px;
}
</style>
