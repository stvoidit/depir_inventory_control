<template>
    <el-form :model="form">
        <div
            v-if="userName.length"
            class="requestCardUserData">
            <div
                v-if="isUserData"
                :style="{ display: 'flex' }">
                <el-avatar
                    shape="square"
                    :size="120"
                    :src="avatar" />
                <div class="userInfoNameMobCabinet">
                    <div class="requestCardUserLine ">
                        <el-icon class="icon-request-dialog">
                            <component :is="`user`" />
                        </el-icon>
                        <el-form-item class="requisites-form-item">
                            <el-input
                                class="none-shadow-input"
                                disabled
                                :model-value="userName" />
                        </el-form-item>
                    </div>
                    <div class="requestCardUserLine">
                        <el-icon class="icon-request-dialog">
                            <phone />
                        </el-icon>
                        <el-form-item
                            v-if="canEditing"
                            class="requisites-form-item"
                            prop="mobileNumber">
                            <el-input
                                v-model="form.mobileNumber"
                                class="none-shadow-input"
                                @keypress="isNumber" />
                            <div
                                v-if="invalidePhoneNum"
                                class="el-form-item__error cabinetError">
                                Поле "Телефон" не должно быть пустым
                            </div>
                        </el-form-item>
                        <div v-else>
                            <el-input
                                class="none-shadow-input"
                                disabled
                                :model-value="mobileNumber" />
                        </div>
                    </div>
                    <div class="requestCardUserLine">
                        <el-icon class="icon-request-dialog">
                            <home-filled />
                        </el-icon>
                        <el-form-item
                            v-if="canEditing"
                            class="requisites-form-item"
                            prop="officeNumber">
                            <el-input
                                v-model="form.officeNumber"
                                class="none-shadow-input" />
                            <div
                                v-if="invalideOfficeNum"
                                class="el-form-item__error cabinetError">
                                Поле "Кабинет" не должно быть пустым
                            </div>
                        </el-form-item>
                        <div v-else>
                            <el-input
                                class="none-shadow-input"
                                disabled
                                :model-value="form.officeNumber" />
                        </div>
                    </div>
                </div>
            </div>
            <div
                v-if="isComment"
                class="requestCardUserLine">
                <el-input
                    v-if="canEditing"
                    v-model="form.customerComment"
                    class="commentArea"
                    type="textarea"
                    :autosize="{ minRows: 2, maxRows: 3 }"
                    resize="none"
                    placeholder=" Введите текст" />
            </div>
            <div v-else>
                {{ form.customerComment }}
            </div>
        </div>
    </el-form>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from "vue";
/** Компонент ЧАСТИ модального окна заявки - данные пользователя */
const props = defineProps({
    avatar: { type: String, default: "" },
    userName: { type: String, default: "" }, // Имя пользователя (ставится автомтически, см. роидетльский компонерт)
    mobileNumber: { type: String, default: "" }, // Мобильный номер
    officeNumber: { type: String, default: "" }, // Номер кабинета
    customerComment: { type: String, default: "" }, // Комментарий заказчика
    canEditing: { type: Boolean, default: false }, // Может ли пользователья редактировать (если он создатель заявки и статус Черновик)
    isUserData: { type: Boolean, default: true },
    isComment: { type: Boolean, default: true }
});
const emit = defineEmits([
    "update:mobileNumber",
    "update:officeNumber",
    "update:customerComment"
]);
/** возможность пользователя вводить только цифры */
const isNumber = (evt: KeyboardEvent) => {
    const keysAllowed: string[] = [
        "0",
        "1",
        "2",
        "3",
        "4",
        "5",
        "6",
        "7",
        "8",
        "9"
    ];
    const keyPressed: string = evt.key;
    if (!keysAllowed.includes(keyPressed)) {
        evt.preventDefault();
    }
};

const invalideOfficeNum = ref(false);
const invalidePhoneNum = ref(false);

const emitedMobileNumber = computed({
    get: () => props.mobileNumber,
    set: (value) => {
        if (value.length) {
            invalidePhoneNum.value = false;
        } else {
            invalidePhoneNum.value = true;
        }
        emit("update:mobileNumber", value);
    }
});

const emitedOfficeNumber = computed({
    get: () => props.officeNumber,
    set: (value) => {
        if (value.length) {
            invalideOfficeNum.value = false;
        } else {
            invalideOfficeNum.value = true;
        }
        emit("update:officeNumber", value);
    }
});

const emitedCustomerComment = computed({
    get: () => props.customerComment,
    set: (value) => emit("update:customerComment", value)
});

const form = reactive({
    mobileNumber: emitedMobileNumber,
    officeNumber: emitedOfficeNumber,
    customerComment: emitedCustomerComment
});

</script>

<style>
.requestCardUserData {
  display: flex;
  width: fit-content;
}

.requisites-form-item {
    margin-bottom: 0;
}

.userInfoNameMobCabinet {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding-left: 2%;
  width: 75%;
}

.icon-request-dialog {
  font-size: 25px !important;
  color: #606266 !important;
}

.requestCardUserLine {
  display: flex;
  align-items: center;
  margin-bottom: 7%;
  font-size: 15px;
  color: #606266;
}

.commentArea {
  width: 300px;
  font-size: 16px;
}

.none-shadow-input {
    width: 100%;
    border: none !important;
}

.username-shadowbox {
    box-shadow: none;
    border-bottom: 1px solid #e4e7ed;
}

.none-shadow-input > .el-input__wrapper {
    box-shadow: none !important;
    border-bottom: 1px solid #e4e7ed;
}

.none-shadow-input.is-disabled {
    cursor: none;
    border: none;
}
.none-shadow-input.is-disabled > .el-input__wrapper {
    background-color: var(--el-input-bg-color,var(--el-fill-color-blank));
    box-shadow: none;
    border-bottom: 1px solid #e4e7ed;
}
.none-shadow-input.is-disabled > .el-input__wrapper > .el-input__inner {
    cursor: default;
    color: var(--el-input-text-color,var(--el-text-color-regular));
    -webkit-text-fill-color: var(--el-input-text-color,var(--el-text-color-regular));
}

.el-form-item__error {
  font-size: 8px;
}

.cabinetError {
  display: flex !important;
}
</style>
