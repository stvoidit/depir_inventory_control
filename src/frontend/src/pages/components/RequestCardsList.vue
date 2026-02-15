<template>
    <el-scrollbar height="65vh">
        <ul
            v-infinite-scroll="() => emit('loadMore')"
            :infinite-scroll-disabled="disableScroll"
            class="requestCardsList">
            <li
                v-for="data in listData"
                :key="data.id"
                class="requestCard"
                @click="goToRequest(data.id)">
                <el-card
                    :id="`small-request-card-${data.id}`"
                    class="box-card"
                    :style="{
                        borderLeft: `20px solid ${colors[data.status.id]}`,
                        backgroundColor: isActiveCard(data.id),
                    }">
                    <template #header>
                        <div class="card-header">
                            <div class="personalDataRequestCard">
                                <div class="userNamePersonalData">
                                    <el-icon class="userInRequests">
                                        <!-- конфликт имен -->
                                        <component :is="`user`" />
                                    </el-icon>
                                    {{ data.customer.fio }}
                                </div>
                                <div class="userPhonePersonalData">
                                    <el-icon class="phoneInRequests">
                                        <phone />
                                    </el-icon>{{ data.mob_number }}
                                </div>
                                <div class="userCabinetPersonalData">
                                    <el-icon class="homeInRequests">
                                        <home-filled />
                                    </el-icon>{{ data.office_number }}
                                </div>
                            </div>
                            <div class="requestStatusDataRequestCard">
                                <div :style="{ color: colorsStatus[data.status.id] }">
                                    {{ data.status.label }}
                                </div>
                                <div class="dataInRequestCard">
                                    {{ data.journal[data.journal.length - 1]?.Changed }}
                                </div>
                            </div>
                        </div>
                    </template>
                    <div class="executiveDataRequestCard">
                        <div>Заявка № {{ data.id }}</div>
                        <div>Всего позиций: {{ data.bucket_size }}</div>
                        <div>{{ data.executor?.fio }}</div>
                    </div>
                </el-card>
            </li>
        </ul>
    </el-scrollbar>
</template>

<script setup lang="ts">
import { ItemsRequest } from "@/api/models";
import { PropType } from "vue";
const props = defineProps({
    listData: {
        type: Array as PropType<ItemsRequest[]>,
        default: () => [] as ItemsRequest[]
    },
    currentID: {
        type: Number as PropType<number|null>,
        default: null,
        required: false
    },
    disableScroll: {
        type: Boolean,
        required: true
    },
    loading: {
        type: Boolean,
        default: false
    }
});
const emit = defineEmits<{
    changeCard: [id: number],
    loadMore: []
}>();

/** При клике на элемент сюда передается ID заявки на которую кликнули.
 * Устанавливает значение текущей заявки + ставит этот ID в хэш URL.
 * см. внутри шаблона */
const goToRequest = (id: number) => {
    //  currentRequest.value = id;
    emit("changeCard", id);
    location.hash = id.toString();
};
/** подсветка выбранной карточки */
const isActiveCard = (requestID: number) => props.currentID === requestID ? "#F4F4F5" : null;
const colors = {
    0: "#FFFFFF",
    1: "#E9E9EB",
    2: "#D9ECFF",
    3: "#FAECD8",
    4: "#c3a6b3",
    5: "#FDE2E2",
    6: "#E1F3D8"
};
const colorsStatus = {
    0: "#FFFFFF",
    1: "#909399",
    2: "#409EFF",
    3: "#E6A23C",
    4: "#c3a6b3",
    5: "#F56C6C",
    6: "#67C23A"
};
</script>

<style>
.box-card {
  width: 100%;
  box-shadow: 0px 3px 5px grey;
}

.box-card > .el-card__header {
    border-bottom: none !important
}
</style>
<style scoped>
.requestCardsList {
  padding: 0;
  list-style: none;
}
.card-header {
  display: flex;
}

.requestCard {
    list-style: none;
    display: flex;
    margin-bottom: 0.5em;
    padding-right: 1em;
}
.personalDataRequestCard {
    width: 70%;
    display: flex;
    flex-direction: column;
    font-size: 13px;
    color: #606266;
}
.userNamePersonalData,
.userPhonePersonalData,
.userCabinetPersonalData {
    display: flex;
    justify-content: flex-start;
}
.userInRequests,
.phoneInRequests,
.homeInRequests {
    font-size: 14px !important;
    padding-right: 2%;
}
.requestStatusDataRequestCard {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    width: 30%;
    font-size: 14px;
}

.dataInRequestCard {
    font-size: 12px;
    color: #909399;
}
.executiveDataRequestCard {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    font-size: 13px;
    color: #606266;
}

</style>
