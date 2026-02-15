<template>
    <el-tabs
        v-model="activeName"
        class="tabs"
        @tab-click="handleClick">
        <template
            v-for="tab in tabs"
            :key="tab.index">
            <el-tab-pane
                v-if="tab.index === 1"
                :name="tab.name"
                class="pane">
                <template
                    #label>
                    <span
                        class="custom-tabs-label">
                        <el-icon class="homeIcon">
                            <home-filled />
                        </el-icon>
                    </span>
                </template>
            </el-tab-pane>
            <el-tab-pane
                v-else-if="tab.index > 1 && tab.show"
                :name="tab.name"
                :label="tab.label"
                class="pane" />
        </template>
    </el-tabs>
</template>

<script setup lang="ts">
import { ref, PropType } from "vue";
import { useRouter } from "vue-router";
import { TabsPaneContext } from "element-plus";
type navTabObject = {
    index: number;
    name: string;
    label: string;
    show: boolean;
};
defineProps({
    tabs: { type: Array as PropType<navTabObject[]>, default: () => [] }
});
const router = useRouter();
const activeName = ref(window.location.pathname);
const handleClick = (pane: TabsPaneContext) => {
    if (pane.props.name && typeof pane.props.name === "string") router.push(pane.props.name);
};
</script>
<style>
.pane {
  cursor: pointer;
}
.el-tabs__item {
  color: #000000;
  font-size: 18px;
}
.tabs {
  display: flex;
  justify-content: center;
  align-items: center;
}

.homeIcon{
  font-size: 35px !important;
  cursor: pointer;
}
</style>
