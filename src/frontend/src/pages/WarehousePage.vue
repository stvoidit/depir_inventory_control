<template>
    <el-main>
        <el-row>
            <el-col :span="6">
                <el-button
                    id="addItemButton"
                    type="primary"
                    @click="dialogVisible = true">
                    Добавить
                </el-button>
                <el-dialog
                    v-model="dialogVisible"
                    destroy-on-close
                    top="10vh"
                    :title="dialogLabels.headerLabel"
                    width="35%"
                    @close="handleClose">
                    <el-form
                        label-position="top"
                        :model="newItem"
                        status-icon
                        :rules="rules"
                        label-width="200px">
                        <div class="editWarehouseItemLineLabel">
                            <div style="color: red">
                                *
                            </div>
                            Наименование
                        </div>
                        <el-form-item>
                            <el-input
                                v-model="newItem.label"
                                class="inputItemCatalog"
                                type="textarea"
                                autosize
                                autocomplete="off" />
                        </el-form-item>
                        <div class="editWarehouseItemLineUnit">
                            <div style="color: red">
                                *
                            </div>
                            Единица измерения
                        </div>
                        <el-form-item>
                            <el-select
                                v-model="newItem.unit"
                                name="unit"
                                class="m-2">
                                <el-option
                                    v-for="item in options"
                                    id="itemOption"
                                    :key="item"
                                    :label="item"
                                    :value="item" />
                            </el-select>
                        </el-form-item>
                    </el-form>
                    <template #footer>
                        <span class="dialog-footer">
                            <el-button
                                id="sendButtonModalWarehouse"
                                type="success"
                                plain
                                :disabled="desabledAddItem"
                                @click="CreateUpdateWarehouseItem">{{ dialogLabels.buttonLabel }}</el-button>
                        </span>
                    </template>
                </el-dialog>
            </el-col>
            <div class="searchLineWarehouse">
                <el-icon
                    id="loupeWarehouse"
                    class="loupe">
                    <search />
                </el-icon>
                <el-input
                    id="searchWarehouse"
                    v-model="searchText"
                    class="search"
                    placeholder="Поиск"
                    :clearable="true" />
            </div>
        </el-row>
        <br />
        <el-row class="warehouseTable">
            <el-col :span="4">
                <div style="margin-bottom: 2em;">
                    <el-switch
                        v-model="showDeleted"
                        size="large"
                        active-text="Показать удаленные"
                        inactive-text="Скрыть удаленные" />
                </div>
                <div>
                    <el-select
                        v-model="limitsFilter"
                        multiple
                        clearable
                        placeholder="Фильтр по лимиту остатка">
                        <el-option
                            v-for="llf in limitsLabelsFilter"
                            :key="llf.value"
                            :label="llf.label"
                            :value="llf.value" />
                    </el-select>
                </div>
            </el-col>
            <el-col
                v-loading="loading"
                :span="16">
                <el-table
                    size="large"
                    header-cell-class-name="wh-table-font-size"
                    :data="computedTableData"
                    :row-class-name="({ row }) => (row.deleted ? 'deleted-item wh-table-font-size' : 'wh-table-font-size')">
                    <el-table-column
                        key="index"
                        width="80"
                        type="index"
                        label="№" />
                    <el-table-column
                        key="photo_b64"
                        width="100"
                        label="Фото">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <ItemPhotoUploader
                                v-if="row.id === newItem.id && editMode"
                                :image-data="row.photo_b64"
                                :alt-name="row.label"
                                @encoded="(encodedString) => handleUploadPhoto(encodedString, row)" />
                            <template v-else>
                                <el-image
                                    v-if="row.photo_b64.length"
                                    :preview-src-list="[row.photo_b64]"
                                    preview-teleported
                                    :src="row.photo_b64" />
                            </template>
                        </template>
                    </el-table-column>
                    <el-table-column
                        key="label"
                        prop="label"
                        label="Наименование">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <el-input
                                v-if="row.id === newItem.id && editMode"
                                v-model="newItem.label"
                                type="textarea"
                                autosize
                                class="inputWarehouse"
                                name="label" />
                            <div v-else>
                                {{ row.label }}
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        key="remains"
                        width="300"
                        prop="label"
                        label="Количество">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <template v-if="row.id === newItem.id && editMode">
                                <el-form
                                    width="300"
                                    label-width="100"
                                    label-position="left">
                                    <el-form-item
                                        label="Остаток"
                                        style="margin-bottom: 1em;">
                                        <el-input-number
                                            v-model="newItem.remains"
                                            :min="0"
                                            :precision="0"
                                            name="remains" />
                                    </el-form-item>
                                    <el-form-item
                                        v-for="(v, k) in limitsLabels"
                                        :key="k"
                                        :label="v">
                                        <el-input-number
                                            v-model="newItem.remains_limits[k]"
                                            :min="0"
                                            :precision="0"
                                            :name="k" />
                                    </el-form-item>
                                </el-form>
                            </template>
                            <div v-else>
                                <span style="margin-right: 1em;">{{ row.remains.toLocaleString() }}</span>
                                <el-tooltip
                                    v-if="row.quantity_reserve"
                                    effect="dark"
                                    placement="top"
                                    content="Кол-во в резерве (в работе)">
                                    <span class="quantity-reserve-tooltip">
                                        [ {{ row.quantity_reserve?.toLocaleString() }} ]
                                    </span>
                                </el-tooltip>
                                <PopoverWarehouseLog
                                    v-if="row.id"
                                    :item-i-d="row.id" />
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        key="unit"
                        width="200"
                        prop="unit"
                        label="Ед. измерения">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <el-select
                                v-if="row.id === newItem.id && editMode"
                                v-model="newItem.unit"
                                name="unit">
                                <el-option
                                    v-for="item in options"
                                    :key="item"
                                    :label="item"
                                    :value="item" />
                            </el-select>
                            <div v-else>
                                {{ row.unit }}
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        key="id"
                        width="80">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <el-icon
                                v-if="row.id === newItem.id && editMode"
                                class="checkIcon icon-custom-wi"
                                @click="CreateUpdateWarehouseItem">
                                <check />
                            </el-icon>
                            <el-icon
                                v-else
                                class="editPenIcon icon-custom-wi"
                                @click="() => editingItem(row, true)">
                                <edit-pen />
                            </el-icon>
                        </template>
                    </el-table-column>
                    <el-table-column
                        key="closeIcon"
                        width="60">
                        <template #default="{ row }: { row: WarehouseItem}">
                            <el-icon
                                v-if="row.id === newItem.id && editMode"
                                class="closeIcon icon-custom-wi"
                                @click="() => handleReset()">
                                <close />
                            </el-icon>
                            <el-icon
                                v-else-if="row.deleted"
                                class="refreshIcon icon-custom-wi"
                                @click="() => DeleteRestoreWarehouseItem(row)">
                                <refresh />
                            </el-icon>
                            <el-icon
                                v-else
                                class="busketIcon icon-custom-wi"
                                @click="() => DeleteRestoreWarehouseItem(row)">
                                <delete />
                            </el-icon>
                        </template>
                    </el-table-column>
                </el-table>
            </el-col>
            <el-col
                :span="4"
                style="text-align: end;">
                <el-tooltip
                    effect="dark"
                    content="Скачать каталог в формате xlsx">
                    <el-link
                        class="el-button is-round"
                        type="info"
                        :underline="false"
                        icon="List"
                        href="api/warehouse_items.xlsx" />
                </el-tooltip>
            </el-col>
        </el-row>
    </el-main>
</template>

<script setup lang="ts">
import { ref, inject, onMounted, reactive, computed, h } from "vue";
import ServiceAPI from "@/api";
import { WarehouseItem, RemainsLimitLabel } from "@/api/models";
import ItemPhotoUploader from "@/pages/components/ItemPhotoUploader.vue";
import PopoverWarehouseLog from "@/pages/components/common/PopoverWarehouseLog.vue";
import { ElNotification, NotificationParams } from "element-plus";

/** инстанс API */
const api: ServiceAPI = inject("api", new ServiceAPI());
/** строка поиска */
const searchText = ref("");
/** флаг загрузки */
const loading = ref(true);
/** флаг редактирования */
const editMode = ref(false);
/** флаг отображения */
const dialogVisible = ref(false);
/** Данные таблицы. Список товаров. */
const tableData = ref<WarehouseItem[]>([]);
/** Показать условно удаленные позиции */
const showDeleted = ref(false);

const limitsLabelsFilter = [
    {
        label: "Мало",
        value: "low"
    },
    {
        label: "Много",
        value: "high"
    }
];
const limitsLabels = {
    "low": "Мало",
    "high": "Много"
};
const limitsFilter = ref<Array<RemainsLimitLabel>>([]);
/** Отфильтрованный список товаров, идет в шаблон */
const computedTableData = computed(() => {
    const filteredData = [...tableData.value].sort((a, b) => {
        if (!a.deleted && !b.deleted) {
            if (a.label.toLowerCase() < b.label.toLowerCase()) {
                return -1;
            } else {
                return 1;
            }
        }
        return 0;
    }).
        filter(wi => showDeleted.value === false && wi.deleted === true ? false : true).
        filter(wi => limitsFilter.value.length ? limitsFilter.value.includes(wi.LimitLavel) : true);

    const cleanedText = searchText.value.trim().toLowerCase();
    if (!cleanedText.length) {
        return filteredData;
    }
    return filteredData.filter((wi) => wi.label.toLowerCase().includes(cleanedText));
});
/** Получение списка товаров с бэка */
const fetchWarehouseItems = async () => {
    loading.value = true;
    await api
        .SelectWarehouseItems()
        .then((data) => (tableData.value = data))
        .catch((reason) => alert(reason.response.data.error))
        .finally(() => (loading.value = false));
};
onMounted(fetchWarehouseItems);
/** "заготовка" для нового товара */
const newItem = ref<WarehouseItem>(WarehouseItem.default());
/** сброс атрибутов нового товара */
const handleClose = () => newItem.value = WarehouseItem.default();
/**сброс изменений при редактировании товара */
const handleReset = () => newItem.value.id = 0;
/** опции выбора единиц измерения для товара */
const options = [
    "шт.",
    "уп.",
    "кор."
];
/** редактирование товара при клике на иконку */
const editingItem = (wi: WarehouseItem, isEditMode = false) => {
    editMode.value = isEditMode;
    newItem.value = WarehouseItem.from(wi);
};

/** в зависимости от того новый предмет или старый, помечен как удаленный или нет, по разному отображаем лэйблы на кнопке */
const dialogLabels = {
    headerLabel: "Добавление новой позиции",
    buttonLabel: "Сохранить"
};
/** Правила валидации для формы. См. в документации фрэймворка для GUI. */
const rules = reactive({
    label: [
        {
            validator: (rule: object, value: string, callback: Function) => {
                if (!value.length)
                    callback(new Error("Поле не должно быть пустым"));
                else callback();
            },
            trigger: "blur",
            required: true
        }
    ],
    unit: [
        {
            validator: (rule: object, value: string, callback: Function) => {
                if (!value.length)
                    callback(new Error("Поле не должно быть пустым"));
                else callback();
            },
            trigger: "blur",
            required: true
        }
    ]
});
/** можно ли добавлять еще новый предмет, динамическое свойство, см в шаблоне */
const desabledAddItem = computed(() => newItem.value.label === "" || newItem.value.unit === "");

/** настройки нотификатора по умолчанию */
const notificationOptions: NotificationParams = {
    title: "",
    duration: 1500,
    showClose: false,
    type: "success"
};
/** Просто удобная обертка для вызова API,
 * если предмет новый, то у него ID=0, значит вызывает добавление,
 * если предмет уже существующий, его ID всегда > 0, вызываем обновление.
 */
const CreateUpdateWarehouseItem = async () => {
    try {
        loading.value = true;
        if (newItem.value.id??0 > 0) {
            editMode.value = false;
            await api.UpdateWarehouseItem(newItem.value)
                .then((data) => (tableData.value = data))
                .catch((reason) => alert(reason.response.data.error))
                .finally(() => {
                    dialogVisible.value = false;
                    handleClose();
                });
            ElNotification({
                ...notificationOptions,
                message: h("div", { style: "color: #3375b9"}, "Обновлено")
            });
        } else {
            await api.CreateWarehouseItem(newItem.value)
                .then((data) => (tableData.value = data))
                .catch((reason) => alert(reason.response.data.error))
                .finally(() => {
                    dialogVisible.value = false;
                    handleClose();
                });
            ElNotification({
                ...notificationOptions,
                message: h("div", { style: "color: #67C23A"}, "Добавлено")
            });
        }
    } catch (error) {
        alert(error);
    } finally {
        loading.value = false;
    }
};
/** Удаляем или восстанавливаем предмет из хранилища.
 * Предметы НЕ удаляются из БД, а имеют флаг - удален предмет или нет,
 * чтобы избежать дублирования предметов.
 */
const DeleteRestoreWarehouseItem = (wi: WarehouseItem) => {
    editingItem(wi);
    newItem.value.deleted = !newItem.value.deleted;
    CreateUpdateWarehouseItem();
};

/** косоватое добавление фотки, из-за промежуточного объекта может возникнуть неоднозначность поведения */
const handleUploadPhoto = (encodedString: string, wi: WarehouseItem) => {
    const payload = JSON.stringify({item_id: wi.id, photo_b64: encodedString});
    if (encodedString.length && encodedString.startsWith("data:image")) {
        fetch("/api/warehouse_items/image", {
            method: "POST",
            headers: {
                "content-type": "application/json"
            },
            body: payload
        }).then((response) => response.text().then(filepath => {
            wi.photo_b64 = filepath;
            ElNotification({
                ...notificationOptions,
                message: h("div", { style: "color: #67C23A"}, "Фото обновлено")
            });
        })).catch(error => {
            alert(error);
        });
    } else {
        fetch("/api/warehouse_items/image", {
            method: "DELETE",
            headers: {
                "content-type": "application/json"
            },
            body: payload
        }).then(() => {
            wi.photo_b64 = "";
            ElNotification({
                ...notificationOptions,
                type: "info",
                message: h("div", { style: "color: #3375b9"}, "Фото удалено")
            });
        }).catch(error => {
            alert(error);
        });
    }
};

/** колл-бэк для sse onmassege */
const sseCallBack = (ev:MessageEvent<string>) => {
    /** простая проверка что мы же являемся инициатором и обновление не требуется */
    if (loading.value === false) {
        fetchWarehouseItems().then(() => {
            if (ev.data === "wh") {
                ElNotification({
                    ...notificationOptions,
                    type: "info",
                    message: h("div", { style: "color: #3375b9; text-align: start;"}, "Каталог обновлен другим пользователем")
                });
            }
        });
    }
};
import { useSEE } from "@/utils";
useSEE(sseCallBack);
</script>

<style>
.wh-table-font-size {
    font-size: 1.25em !important;
}

.el-table__inner-wrapper::before {
    content: none !important;
}

.inputWarehouse {
    line-height: 0px !important;
}

.el-input__inner {
    height: 26px;
}

.searchLineWarehouse {
    display: flex;
    align-items: center;
    justify-content: space-evenly;
    width: 50%;
}

.search {
    width: 90% !important;
    border: 1px solid #e4e7ed;
    border-radius: 5px;
}

.loupe {
    font-size: 23px !important;
}

.editWarehouseItemLineLabel,
.editWarehouseItemLineUnit {
    display: flex;
    align-items: flex-start;
    font-size: 15px;
    color: black;
    padding: 3% 0% 2% 0%;
}

.el-dialog__header {
    text-align: center;
}

.icon-custom-wi {
    font-size: 20px !important;
    cursor: pointer;
}

.editPenIcon {
    color: #00bfff !important;
}

.busketIcon,
.closeIcon {
    color: red !important;
}

.refreshIcon,
.checkIcon {
    color: #32cd32 !important;
}

.inputItemCatalog {
    width: 90%;
    border: 1px solid #c0c4cc;
    border-radius: 5px;
}
.deleted-item {
    background-color: #fcd3d3 !important;
}
.quantity-reserve-tooltip {
    margin-right: 1em;
    cursor: help;
    opacity: 75%;
    font-size: 0.85em;
}
</style>
