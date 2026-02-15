<template>
    <DialogWrapper
        v-model:dialog-visible="dialogVisible"
        :is-request="false"
        button-title="Добавить"
        :is-default="false"
        :is-success="true"
        dialog-width="60%">
        <div class="searchLineInCatalogModal">
            <el-input
                id="placeholderSearch"
                v-model="searchText"
                placeholder="Поиск"
                autofocus
                clearable>
                <template #prefix>
                    <el-icon class="el-input__icon">
                        <search />
                    </el-icon>
                </template>
            </el-input>
        </div>
        <el-scrollbar height="40vh">
            <el-table
                v-loading="loading"
                flex
                :data="computedTableData"
                @row-click="handleRowClick">
                <el-table-column
                    key="checkbox"
                    width="70"
                    prop="id">
                    <template #default="{ row } : {row: WarehouseItem}">
                        <input
                            v-model="row.isChecked"
                            name="active"
                            type="checkbox" />
                    </template>
                </el-table-column>
                <el-table-column
                    key="id"
                    width="50"
                    type="index"
                    label="№" />
                <el-table-column
                    key="photo_b64"
                    label="Фото"
                    width="80">
                    <template #default="{ row } : {row: WarehouseItem}">
                        <el-image
                            v-if="row.photo_b64.length"
                            :preview-src-list="[row.photo_b64]"
                            :preview-teleported="true"
                            :src="row.photo_b64" />
                    </template>
                </el-table-column>
                <el-table-column
                    key="label"
                    prop="label"
                    label="Наименование" />
                <el-table-column
                    key="quantity"
                    label="Количество"
                    width="250">
                    <template #default="{ row } : {row: WarehouseItem}">
                        <el-input-number
                            v-if="canEditing && row.isChecked"
                            id="quantityWarehouseModal"
                            v-model="row.quantity"
                            :min="0"
                            :max="row.RemainWithReserve"
                            :precision="0" />
                    </template>
                </el-table-column>
                <el-table-column
                    key="unit"
                    prop="unit"
                    label="Ед. измерения"
                    width="180">
                    <template #default="{ row } : {row: WarehouseItem}">
                        <el-row>
                            <el-col :span="12">
                                {{ row.unit }}
                            </el-col>
                            <el-col :span="12">
                                <BatteryIcon :icon-type="row.LimitLavel" />
                            </el-col>
                        </el-row>
                    </template>
                </el-table-column>
            </el-table>
        </el-scrollbar>
        <el-button
            v-if="canEditing"
            id="buttonCatalogModal"
            plain
            button-type="primary"
            @click="acceptBucket">
            Добавить
        </el-button>
    </DialogWrapper>
</template>

<script setup lang="ts">
import DialogWrapper from "@/pages/components/common/DialogWrapper.vue";
import BatteryIcon from "@/pages/components/common/BatteryIcon.vue";
import { ref, computed, inject, onMounted } from "vue";
import { WarehouseItem } from "@/api/models";
import ServiceAPI from "@/api";
import { PropType } from "vue";

const props = defineProps({
    modelValue: {
        type: Array as PropType<Array<WarehouseItem>>,
        required: true
    },
    canEditing: { type: Boolean, default: false },
    disabledExecute: { type: Boolean, default: true } // флаг, дизэйблим для исполнителя
});
const emit = defineEmits(["update:modelValue"]);
const api: ServiceAPI = inject("api", new ServiceAPI());
const searchText = ref("");
const loading = ref(true);
const dialogVisible = ref(false);
const tableData = ref<WarehouseItem[]>([]);

// TODO: тут нужно добавить SSE с обновлением каталога для синхронизации

const toggleDialog = () => {
    dialogVisible.value = !dialogVisible.value;
};
const handleRowClick = ({ id }, row: any) => {
    if (!row) return;
    if ([
        "quantity",
        "photo_b64"
    ].includes(row.rawColumnKey)) return;
    computedTableData.value.map((data) => {
        if (data.id === id) {
            data.isChecked = !data.isChecked;
            data.quantity = 1;
        }
        return data;
    });
};

const computedTableData = computed(() => {
    const editedData = [...tableData.value].filter(wi => wi.remains > 0)
        .sort((a, b) => {
            let aItem = a.label.toLowerCase();
            let bItem = b.label.toLowerCase();
            if (aItem < bItem) {
                return -1;
            }
            if (aItem > bItem) {
                return 1;
            }
            return 0;
        })
        .map(getSelectedItems);
    const cleanedText = searchText.value.trim().toLowerCase();
    if (!cleanedText.length) {
        return editedData;
    }

    return editedData.filter((wi: WarehouseItem) =>
        wi.label.toLowerCase().includes(cleanedText)
    );
});

const getSelectedItems = (wi: WarehouseItem) => {
    const selectedItem = props.modelValue.find((item) => item.id === wi.id);
    if (wi.id === selectedItem?.id) {
        wi.quantity = selectedItem.quantity;
        wi.quantity_issued = selectedItem.quantity;
        wi.isChecked = true;
    }
    return wi;
};

const fetchWarehouseItems = async () => {
    loading.value = true;
    await api
        .SelectWarehouseItems()
        .then((data) => tableData.value = data.filter((wi) => wi.deleted === false))
        .catch((reason) => alert(reason.response.data.error))
        .finally(() => loading.value = false);
};
onMounted(fetchWarehouseItems);

/** При нажатии "добавить" фильтруем список с флагами isChecked и через эмит обновляем список в атрибуте родительского элемента */
const acceptBucket = () => {
    const checkedValues = tableData.value.map(getSelectedItems).filter((wi) => wi.isChecked);
    emit("update:modelValue", checkedValues);
    toggleDialog();
};
</script>

<style scoped>
.searchLineInCatalogModal {
  display: flex;
  justify-content: space-evenly;
  align-items: center;
  padding-bottom: 15px;
}

.loupe {
  font-size: 22px;
}

.el-input {
  border: 1px solid #c0c4cc;
  height: 26px;
  border-radius: 5px;
}

.el-table th.el-table__cell > .cell {
  color: #909399;
}

.el-table--border .el-table__cell {
  font-size: 16px;
  color: #606266;
}

#buttonCatalogModal {
  margin-left: 85%;
  margin-top: 3%;
  color: #409eff !important;
  background-color: #ecf5ff !important;
  border-color: #b3d8ff !important;
}

.el-dialog__header {
  text-align: center;
}

.el-dialog__title {
  font-size: 24px;
}
</style>
