<template>
    <el-popover
        placement="right"
        :width="600"
        trigger="click"
        @before-enter="beforeEnter">
        <template #reference>
            <el-button
                link
                type="primary"
                icon="Memo" />
        </template>
        <el-table
            v-loading="loading"
            height="25vh"
            header-cell-class-name="table-journal-wh-font-size"
            row-class-name="table-journal-wh-font-size"
            size="small"
            border
            :data="logs"
            current-row-key="event_id">
            <el-table-column
                v-for="f in fields"
                :key="f.prop"
                :prop="f.prop"
                :label="f.label"
                :formatter="f.formatter" />
        </el-table>
    </el-popover>
</template>

<script setup lang="ts">
import { shallowRef, ref } from "vue";
type JournalWarehouseRow = {
    event_time: string;
    event_id: string;
    item_id: number;
    quantity_before: number;
    quantity_after: number;
    event_user_id: number;
    event_type: string;
    user: {
        id: number;
        shortname: string;
    }
}
const props = defineProps({
    itemID: {
        type: Number,
        required: true
    }
});
const loading = ref(false);
const logs = shallowRef<JournalWarehouseRow[]>([]);
const beforeEnter = () => {
    loading.value = true;
    fetch(`/api/journal_warehouse/${props.itemID}`).
        then(response => response.json()).
        then(body => logs.value = body).
        catch(error => alert(error)).
        finally(() => loading.value = false);
};
const fields = [
    {
        label: "Время",
        prop: "event_time",
        formatter: (row: any, column: any, cellValue: string) => (new Date(cellValue)).toLocaleString()
    },
    {
        label: "Кол-во до",
        prop: "quantity_before",
        formatter: (row: any, column: any, cellValue: number) => cellValue.toLocaleString()
    },
    {
        label: "Кол-во после",
        prop: "quantity_after",
        formatter: (row: any, column: any, cellValue: number) => cellValue.toLocaleString()
    },
    {
        label: "Пользователь",
        prop: "user.shortname"
    }
];

</script>

<style>
.table-journal-wh-font-size {
    font-size: 1em !important;
}
</style>
