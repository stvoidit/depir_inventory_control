<template>
    <div
        v-if="showExecutors"
        class="buttonsExecutorsContainer">
        <el-collapse
            v-model="showCollapse"
            accordion
            @change="(value) => showCollapse = value.toString()">
            <el-collapse-item name="executorsFilter">
                <template #title>
                    <h6 class="collapse-title">
                        Исполнители
                    </h6>
                </template>
                <el-radio-group
                    v-model="radio"
                    class="executorsOptions"
                    @change="onChange">
                    <div
                        v-for="c in computedOptions"
                        :key="c.id"
                        class="executorsRadioGroup">
                        <div class="radioButtons">
                            <el-radio
                                id="executorRadio"
                                v-model="c.checked"
                                :label="c.label" />
                        </div>
                    </div>
                </el-radio-group>
            </el-collapse-item>
        </el-collapse>
    </div>
</template>

<script setup lang="ts">
import { computed, PropType, ref } from "vue";
import { User } from "@/api/models";
const props = defineProps({
    modelValue: { type: Array as PropType<Array<number>>, required: true },
    options: { type: Array as PropType<Array<User>>, default: () => [] },
    showExecutors: { type: Boolean, default: true }
});
const emit = defineEmits(["update:modelValue"]);
/** Тут логика такая, при клике на чекбокс юзера, в компонентвыше делается эмит нового списка ID юзеров.
 * modelValue - это список ID юзеров с родительского компонента, его мы легитимно можем менять через нативные эмиты Vue.
 */
const radio = ref("Все");
const showCollapse = ref("");
const computedOptions = computed(() =>
    [
        { id: 1, label: "Все", checked: true },
        ...props.options.map((u) => ({
            id: u.id,
            label: u.shortname,
            checked: false
        }))
    ]
);
const onChange = (value: string|number|boolean) => {
    /** очень странный фикс для FireFox, который требует деструктуризации
     * Для корректного фильтра по "Все" нужно отправлять пустой массив
     */
    if(value === "Все") {
        computedOptions.value.forEach((c) => (c.checked = false));
    } else {
        computedOptions.value.forEach((c) => ( c.label === value ? c.checked = true : c.checked = false));
    }
    emit(
        "update:modelValue",
        computedOptions.value.filter((value) => value.checked).map((value) => value.id)
    );
};
</script>
<style>
.buttonsExecutorsContainer {
  width: 200px;
}

.collapse-title {
  font-size: 16px;
  margin-left: 5%;
}

.executorsOptions {
  display: flex;
  flex-direction: column;
}

.executorsRadioGroup {
  width: 90%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.radioButtons {
  margin-left: 5%;
  font-size: 16px;
}
</style>
