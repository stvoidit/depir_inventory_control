<template>
    <div
        v-if="showStatuses"
        class="buttonsStatusContainer">
        <h6 class="status">
            Статусы
        </h6>
        <el-radio-group
            v-model="radio"
            class="statuses"
            @change="onChange">
            <div
                v-for="s in computedStatuses"
                :key="s.id"
                class="radioButtonsGroup">
                <div class="buttons">
                    <el-radio
                        id="statusRadio"
                        v-model="s.checked"
                        :label="s.label" />
                </div>
                <span
                    class="requestNum"
                    :style="{ backgroundColor: s.color }">{{
                        requestsNum[s.id] ?? 0
                    }}</span>
            </div>
        </el-radio-group>
    </div>
    <div
        v-else
        class="onlyNumberButtons">
        <div
            v-for="s in computedStatuses"
            :key="s.id"
            class="numButtonsGroup">
            <div
                id="numInFilter"
                :class="[s.label === radio ? 'selected' : '', 'num']"
                :style="{ backgroundColor: s.color }"
                @click="() => filterByNum(s.id)">
                {{ requestsNum[s.id] ?? 0 }}
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, PropType } from "vue";

defineProps({
    modelValue: { type: Array as PropType<Array<number>>, required: true },
    requestsNum: { type: Object, default: () => {} },
    showStatuses: { type: Boolean, default: true }
});
const emit = defineEmits(["update:modelValue"]);

/** Компонент работает почти так же как src/pages/components/ExecutorsFilter.vue
 * но сам знает о всех доступных статусах и эмитит в родительский компонент список выбранных.
 */
const statuses = ref([
    { id: 0, label: "Все", checked: false, color: "#FFFFFF" },
    { id: 1, label: "Черновик", checked: false, color: "#E9E9EB" },
    { id: 2, label: "Новая", checked: false, color: "#D9ECFF" },
    { id: 3, label: "В работе", checked: false, color: "#FAECD8" },
    { id: 4, label: "Отложено", checked: false, color: "#c3a6b3" },
    { id: 5, label: "Отказано", checked: false, color: "#FDE2E2" },
    { id: 6, label: "Выдано", checked: false, color: "#E1F3D8" }
]);

const radio = ref("Все");
const computedStatuses = computed(() =>statuses.value);
const onChange = (value: string|number|boolean) => {
    for (const s of statuses.value) {
        if (value === "Все") {
            computedStatuses.value.forEach((s) => (s.checked = true));
        } else {
            if (s.label === value) {
                s.checked = true;
            } else {
                s.checked = false;
            }
        }
        emit(
            "update:modelValue",
            computedStatuses.value.filter((s) => s.checked).map((s) => s.id)
        );
    }
};

const filterByNum = (id: number) => {
    const stat = statuses.value.find((s) => s.id === id) ?? statuses.value[0];
    radio.value = stat.label;
    onChange(stat.label);
};

</script>

<style scoped>
.status {
  font-size: 16px;
  margin: 7% 0% 7% 5%;
}

.statuses {
  display: flex;
  flex-direction: column;
}

.radioButtonsGroup {
  width: 90%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.buttons {
  margin-left: 5%;
  font-size: 16px;
}

.requestNum {
  font-size: 14px;
  border-width: 1px 1px 1px 1px;
  border-style: solid;
  border-color: #909399;
  min-width: 22px;
  height: 22px;
  display: flex;
  border-radius: 10%;
  margin: 3%;
  padding: 0.15em 0.25em;
  align-items: center;
  justify-content: center;
}

.buttonsStatusContainer {
  width: 200px;
}

.onlyNumberButtons {
  width: 30px;
  height: 300px;
  display: flex;
  flex-direction: column;
  justify-content: space-around;
}

.numButtonsGroup {
  display: flex;
  justify-content: center;
}

.num {
  display: flex;
  align-items: center;
  justify-content: center;
  border-width: 1px 1px 1px 1px;
  border-style: solid;
  border-color: #909399;
  border-radius: 10%;
  width: 20px;
  height: 20px;
  font-size: 14px;
  cursor: pointer;
}

.selected {
  box-shadow: 0px 1px 4px 5px rgb(0 0 255 / 30%);
}
</style>
