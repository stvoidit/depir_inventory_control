<template>
    <div class="requestHeader">
        <div class="iconsInRequestHeader">
            <el-tooltip
                effect="light"
                content="сохранить"
                placement="bottom">
                <el-button
                    v-if="canSaveForm"
                    id="saveChange"
                    link
                    @click="emit('saveChange', true)">
                    <el-icon><check /></el-icon>
                </el-button>
            </el-tooltip>
            <el-popconfirm
                v-if="request.IsDraft"
                confirm-button-text="Да"
                cancel-button-text="Нет"
                title="Удалить заявку?"
                @confirm="emit('confirmDelete', true)">
                <template #reference>
                    <el-icon class="busketInRequestIcon">
                        <delete />
                    </el-icon>
                </template>
            </el-popconfirm>
        </div>
        <div class="headerTitleNameReq">
            {{ `Заявка №${request.id}` }}
            <el-tooltip
                effect="light"
                content="скопировать ссылку"
                placement="bottom">
                <el-button
                    id="copyLink"
                    link
                    @click="copyLink">
                    <el-icon><Link /></el-icon>
                </el-button>
            </el-tooltip>
            <el-tooltip
                v-if="request.status.id >= 3"
                effect="light"
                content="распечатать заявку"
                placement="bottom">
                <el-button
                    id="printButton"
                    link
                    @click="printRequest">
                    <el-icon><Printer /></el-icon>
                </el-button>
            </el-tooltip>
        </div>
        <div class="headerTitle">
            <el-tooltip
                v-model="showTooltipStatus"
                class="box-item"
                effect="light"
                placement="bottom-start">
                <template #content>
                    <div
                        ref="refStpes"
                        class="steps">
                        <el-steps
                            direction="vertical"
                            :active="request.journal.length - 1"
                            finish-status="process"
                            process-status="success">
                            <el-step
                                v-for="(req, index) in request.journal"
                                id="stepStatus"
                                :key="index">
                                <template #title>
                                    {{ req.status.label }}
                                </template>
                                <template #description>
                                    <div>{{ req.user.shortname }}</div>
                                    <div>{{ req.Changed }}</div>
                                </template>
                            </el-step>
                        </el-steps>
                    </div>
                </template>
                <span
                    :style="{ color: colorsStatus[request.status.id], cursor: 'help' }"
                    @mouseenter="toggleTooltipStatus"
                    @mouseleave="toggleTooltipStatus">{{ request.StatusLabel }}</span>
            </el-tooltip>
        </div>
    </div>
</template>

<script setup lang="ts">
import { PropType, ref, nextTick, ComponentPublicInstance } from "vue";
import { ElNotification } from "element-plus";
import { ItemsRequest } from "@/api/models";
const props = defineProps({
    request: {
        type: Object as PropType<ItemsRequest>,
        required: true
    },
    canSaveForm: {
        type: Boolean,
        required: true
    }
});
const emit = defineEmits<{
    saveChange: [confirm: boolean],
    confirmDelete: [confirm: boolean]
}>();

const colorsStatus = {
    0: "#FFFFFF",
    1: "#909399",
    2: "#409EFF",
    3: "#E6A23C",
    4: "#c3a6b3",
    5: "#F08080",
    6: "#67C23A"
};
const showTooltipStatus = ref(false);
const refStpes = ref<ComponentPublicInstance<HTMLDivElement>>();
const toggleTooltipStatus = () => {
    showTooltipStatus.value = !showTooltipStatus.value;
    nextTick(() => {
        if (showTooltipStatus.value == true && refStpes.value) {
            refStpes.value.scrollTo({
                top: refStpes.value.scrollHeight,
                behavior: "smooth"
            });
        }
    });
};


/** копирование location в буфер обмена */
const copyLink = () => {
    const el = document.createElement("input");
    el.value = window.location.href;
    el.readOnly = true;
    document.body.appendChild(el);
    el.select();
    document.execCommand("copy");
    document.body.removeChild(el);
    ElNotification({
        title: "",
        message: "ссылка скопирована",
        type: "info",
        duration: 1000,
        showClose: false
    });
};
/** печать в PDF */
const printRequest = () => {
    const hideFrame = document.createElement("iframe");
    hideFrame.onload = function() {
        const frame = this as HTMLIFrameElement;
        if (frame.contentWindow) frame.contentWindow.onafterprint = () => hideFrame.remove();
        frame.contentWindow?.print();
    };
    hideFrame.style.display = "none";
    hideFrame.src = `/api/request/pdf/${props.request.id}`;
    document.body.appendChild(hideFrame);
};
</script>

<style scoped>
.requestHeader {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background-color: #f4f4f5;
    height: 2.25em;
}
.iconsInRequestHeader {
  display: flex;
  width: 10%;
  justify-content: space-evenly;
  align-items: center;
}
.headerTitle {
    text-align: end;
    margin-right: 2.75em;
}

.headerTitleNameReq {
    text-align: center;
}

.steps {
    max-height: 550px;
    overflow-y: scroll;
    width: 200px;
}

.busketInRequestIcon {
  font-size: 20px !important;
  cursor: pointer;
  color: red;
}

.box-item {
  font-size: 14px;
}
</style>
