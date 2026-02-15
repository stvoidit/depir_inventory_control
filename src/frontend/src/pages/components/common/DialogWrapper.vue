<template>
    <div>
        <slot
            v-if="isDefault"
            name="button">
            <el-button
                id="statusButton"
                plain
                :type="buttonType ? buttonType : 'success'"
                @click="toggleDialog">
                {{ buttonTitle }}
            </el-button>
        </slot>
        <div v-else-if="!isDefault && isSuccess">
            <el-button
                id="addButton"
                plain
                type="primary"
                @click="toggleDialog">
                {{ buttonTitle }}
            </el-button>
        </div>
        <div
            v-else
            @click="toggleDialog">
            <button class="requestLogoButton">
                <el-icon :style="{ 'font-size': 40 + 'px' }">
                    <edit />
                </el-icon>
                <p>Заявка на канцелярскую продукцию</p>
            </button>
        </div>
        <el-dialog
            v-model="innerDialogVisible"
            :title="computedDialogTitle"
            top="10vh"
            height="100%"
            :width="dialogWidth"
            destroy-on-close>
            <slot />
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { computed, PropType } from "vue";
const props = defineProps({
    isDefault: { type: Boolean, default: true },
    buttonTitle: { type: String, default: "" },
    isRequest: { type: Boolean, default: true },
    isSuccess: { type: Boolean, default: true },
    dialogVisible: { type: Boolean, default: false },
    dialogTitle: { type: String, default: "" },
    buttonType: { type: String as PropType<"" | "default" | "text" | "success" | "warning" | "info" | "primary" | "danger">, default: "" },
    dialogWidth: { type: String, default: "50%"}
});

const emit = defineEmits<{
    "update:dialogVisible": [visible: boolean]
}>();
/** данный computed является посредником между внутренним состоянием в шаблоне и родительским значением dialogVisible.
 * т.к. внутри этого компонента используются el-dialog, который мутируют через v-model значения по ссылке,
 * то нельзя давать ссылку на обычный props, т.к. они являются по умолчанию ЗНАЧЕНИЯМИ, а не ССЫЛКАМИ.
 * Поэтому мутация переменной в родителе нужно делать через инструмент vue в виде emit - так кидается сообщение родительскому компоненту.
 */
const innerDialogVisible = computed({
    get: () => props.dialogVisible,
    set: (value: boolean) => emit("update:dialogVisible", value)
});
/** Данная переключалка по сути должна не мутировать значение на прямую, а так же как в сеттере computed эмитить сообщение родителю */
const toggleDialog = () => {
    emit("update:dialogVisible", !props.dialogVisible);
};
const computedDialogTitle = computed(() => {
    if (props.isRequest === false) {
        return "Каталог";
    } else {
        return props.dialogTitle ? props.dialogTitle : "Новая заявка";
    }
});

</script>

<style scoped>
.requestLogoButton{
  width: 350px;
  margin-left: 15px;
}
</style>
