<template>
    <el-table
        v-show="modelValue.length"
        class="tableWarehouseItemsTable"
        :data="modelValue"
        :cell-style="cellStyle"
        @row-click="rowClick">
        <el-table-column
            label="№"
            type="index"
            width="45" />
        <el-table-column
            label="Фото"
            width="60">
            <template #default="{ row } : { row: WarehouseItem }">
                <el-image
                    v-if="row.photo_b64.length"
                    :preview-src-list="[row.photo_b64]"
                    :preview-teleported="true"
                    :src="row.photo_b64" />
            </template>
        </el-table-column>
        <el-table-column
            id="titleColumn"
            prop="label"
            label="Наименование">
            <template #default="{ row } : { row: WarehouseItem }">
                <span>{{ row.label }}, {{ row.unit }}</span>
            </template>
        </el-table-column>
        <el-table-column
            class="quantityColumn"
            prop="quantity"
            label="Запрошено"
            width="150">
            <template #default="{ row } : { row: WarehouseItem }">
                <template v-if="canEditing">
                    <el-input-number
                        v-if="row.RemainWithReserve > 0"
                        id="inputNumWarehouseItem"
                        v-model="row.quantity"
                        :class="row.quantity === 0 && 'input-error'"
                        size="small"
                        :min="0"
                        :max="row.QuantityMaxLimit"
                        :precision="0" />
                    <div v-else>
                        <small class="error-color">товар закончился</small>
                    </div>
                    <div v-if="row.RemainWithReserve < row.quantity">
                        <small class="error-color">товара не хватает</small>
                    </div>
                </template>
                <span v-else>{{ row.quantity }}</span>
            </template>
        </el-table-column>
        <el-table-column
            v-if="!canEditing && showExecute"
            class="quantityColumn"
            prop="quantity_issued"
            label="Выдано"
            width="150">
            <template #default="{ row } : { row: WarehouseItem }">
                <template v-if="!disabledExecute">
                    <el-input-number
                        id="quantity_issued"
                        v-model="row.quantity_issued"
                        size="small"
                        :min="0"
                        :max="row.QuantityMinLimit"
                        :precision="0" />
                    <div v-if="row.remains === 0">
                        <small class="error-color">товар закончился</small>
                    </div>
                    <div v-else-if="row.remains < row.quantity">
                        <small class="error-color">товара не хватает</small>
                    </div>
                </template>
                <span v-else>{{ row.quantity_issued }}</span>
            </template>
        </el-table-column>
        <el-table-column
            v-if="showExecute"
            style="cursor: pointer !important;"
            label="Выдано"
            width="80"
            prop="issued">
            <template #header>
                <el-checkbox
                    id="issuedCheckboxMain"
                    v-model="checkAll"
                    :disabled="disabledExecute"
                    :indeterminate="isIndeterminate"
                    @change="handleCheckAllChange" />
            </template>
            <template #default="{ row } : { row: WarehouseItem }">
                <div class="row">
                    <el-checkbox
                        :model-value="row.issued"
                        :disabled="disabledExecute"
                        size="large"
                        @click.prevent />
                </div>
            </template>
        </el-table-column>
        <el-table-column
            v-if="canEditing"
            width="60">
            <template #default="scope">
                <el-icon
                    id="deleteButtonMainPosition"
                    style="cursor: pointer"
                    type="danger"
                    @click.prevent="deleteRow(scope.$index)">
                    <close />
                </el-icon>
            </template>
        </el-table-column>
    </el-table>
</template>

<script lang="ts" setup>
import { PropType, ref, computed, watch, onMounted } from "vue";
import { WarehouseItem } from "@/api/models";
/** Компонент заявки выбранные предметы из каталога */
const props = defineProps({
    /** v-model, ссылка на оригинальный список внутри заявки */
    modelValue: {
        type: Array as PropType<Array<WarehouseItem>>,
        required: true
    },
    /** юзер может редактировать */
    canEditing: { type: Boolean, default: false },
    /** показывать для исполнителя */
    showExecute: { type: Boolean, default: false },
    /** дизейблим для исполнителя */
    disabledExecute: { type: Boolean, default: true }
});
const emit = defineEmits(["update:modelValue"]);

const deleteRow = (index: number) => {
    const copyArray = [...props.modelValue];
    copyArray[index].isChecked = false;
    copyArray.splice(index, 1);
    emit("update:modelValue", copyArray);
};
/**
 * хэндлер мульисилекта в шапке таблицы.
 * тут делается не совсем корректная мутация - внутри самого modelValue над элементами списка,
 * но с точки зрения ссылок на объекты это ок и для vue o_O
 */
const isIndeterminate = computed(() => {
    const countIssued = props.modelValue.reduce(
        (sum, wi) => (wi.issued ? (sum = sum + 1) : sum),
        0
    );
    return countIssued > 0 && countIssued < props.modelValue.length;
});
const checkAll = ref(false);
const handleCheckAllChange = (check: boolean|string|number) => {
    const copyArray = [...props.modelValue];
    if (check) {
        props.modelValue.forEach((wi) => (wi.issued = true));
    } else {
        props.modelValue.forEach((wi) => (wi.issued = false));
    }
    emit("update:modelValue", copyArray);
};
/** функция для проверки выбраны ли все позиции вручную */
const checkAllIssued = () => {
    const countIssued = props.modelValue.reduce(
        (sum, wi) => (wi.issued ? (sum = sum + 1) : sum),
        0
    );
    if (countIssued === props.modelValue.length) checkAll.value = true;
    else checkAll.value = false;
};
/** следим чтобы если юзер сам прокликает все чекбоксы, то поставить флажок в true */
watch(props.modelValue, checkAllIssued);
/** в момент монтажа компонента проверяем выбраны ли все позиции */
onMounted(checkAllIssued);

const rowClick = (row: WarehouseItem, column: any) => {
    if (column.property === "issued") row.issued = !row.issued;
};
const cellStyle = ({ column }: { column: any }) => {
    if (column.property === "issued") return {cursor: "pointer"};
    return {};
};
</script>

<style scoped>
.tableWarehouseItemsTable {
  font-size: 16px;
}

.el-input {
  border: 1px solid #c0c4cc;
  border-radius: 5px;
  font-size: 18px;
  height: 26px;
}

.el-icon {
  font-size: 35px;
  color: red;
}

.input-error {
  border: 1px solid red;
  border-radius: 5px;
}
.error-color {
    color: #F56C6C;
}
</style>
