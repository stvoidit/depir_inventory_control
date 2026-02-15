<template>
    <el-main>
        <el-row>
            <el-col class="searchLineContainer">
                <div class="searchLineInRolesSettings">
                    <el-icon
                        id="searchLoupeRolesSettings"
                        class="searchLoupe">
                        <search />
                    </el-icon>
                    <el-input
                        id="inputRolesSettings"
                        v-model="searchText"
                        placeholder="Поиск"
                        :clearable="true"
                        @input="delaySearch" />
                </div>
            </el-col>
            <el-col
                :offset="18"
                :span="6"
                style="text-align: end" />
        </el-row>
        <br />
        <el-row>
            <el-col>
                <el-table
                    v-loading="loading"
                    current-row-key="id"
                    row-key="id"
                    height="70vh"
                    :data="computedUsers"
                    class="rolesSettingsTable">
                    <el-table-column
                        id="departmentRolesSettings"
                        :filters="uniqueDepartments"
                        :filter-method="filterDepartment"
                        prop="department_label"
                        label="Отдел" />
                    <el-table-column label="ФИО">
                        <template #default="{ row }: { row: MegaplanUser}">
                            <div style="font-weight: bold">
                                {{ row.fio }}
                            </div>
                            <div>{{ row.position }}</div>
                        </template>
                    </el-table-column>
                    <el-table-column label="Роль пользователя">
                        <template #default="{ row }: { row: MegaplanUser}">
                            <el-radio-group
                                v-model="row.role"
                                class="ml-1"
                                @change="onChange(row)">
                                <el-radio
                                    v-for="role in availableRoleOptions"
                                    id="userRole"
                                    :key="role.label"
                                    :label="role.value">
                                    {{ role.label }}
                                </el-radio>
                            </el-radio-group>
                        </template>
                    </el-table-column>
                </el-table>
            </el-col>
        </el-row>
    </el-main>
</template>

<script setup lang="ts">
import { inject, onMounted, ref, computed } from "vue";
import { useRouter } from "vue-router";
import ServiceAPI from "@/api";
import { MegaplanUser, UserMode } from "@/api/models";
import { ElNotification } from "element-plus";

const api: ServiceAPI = inject("api", new ServiceAPI()); // инстанс API
const users= ref<MegaplanUser[]>([]); // Список пользователей мегаплана
const loading = ref(false); // флаг загрузки для визуализации
const availableRoleOptions = [
    { label: "Заказчик", value: UserMode.CUSTOMER },
    { label: "Исполнитель", value: UserMode.EXECUTOR },
    { label: "Администратор", value: UserMode.ADMIN }
];
const toggleLoading = () => (loading.value = !loading.value); // коллбэк переключалка флага
const router = useRouter();
/** Получаем список пользователей с бэка */
const fetchMegaplanUser = () => {
    toggleLoading();
    api
        .SelectUsers()
        .then((data) => (users.value = data))
        .catch((reason) => {
            if (reason.response.status === 403) router.push("/");
            else alert(reason.response.data.error);
        })
        .finally(toggleLoading);
};
onMounted(fetchMegaplanUser);
//* фильтр по всей таблице поисковая строка*/
const searchText = ref(""); // строка поиска
const _searchText = ref(""); // реальная строка на которую реагирует computedUsers
let timerID: NodeJS.Timeout | null = null; // ID таймера
let waitPrimise: Promise<any> | null = null; // что-то типа симафора, новый промис не ставится, пока не завершиться прошлый
const delaySearch = async (value: string) => {
    searchText.value = value;
    if (waitPrimise) await waitPrimise;
    if (timerID) clearTimeout(timerID);
    _searchText.value = value.trim().toLowerCase();
    timerID = setTimeout(
        () =>
            (waitPrimise = new Promise((resolve) => setTimeout(resolve, 1000)))
    );
};
const computedUsers = computed(() => {
    const cleanedText = _searchText.value;
    if (!cleanedText.length) {
        return users.value;
    }
    return users.value.filter(
        (u) =>
            u.department_label.toLowerCase().includes(cleanedText) ||
            u.fio.toLowerCase().includes(cleanedText) ||
            u.position.toLowerCase().includes(cleanedText)
    );
});
/** В таблице нет кнопочек сохранения и пр, на API отправляются данные сразу по события клика по чекбоксам */
const onChange = (user: MegaplanUser) =>
    api.ChangeRole(user).then(() =>
        ElNotification({
            title: "сохранено",
            type: "success",
            duration: 750,
            showClose: false
        })
    );
/** Костыль, уникальный список отделов, который собираем пробегая по всем юзерам.
 * Нужен для фильтра таблицы.
 */
const uniqueDepartments = computed(() => {
    const likeSet: Map<number, { text: string; value: number }> = new Map();
    for (const u of users.value) {
        if (!likeSet.has(u.department_id)) {
            likeSet.set(u.department_id, {
                text: u.department_label,
                value: u.department_id
            });
        }
    }
    return Array.from(likeSet.values()).sort((a, b) =>
        a.text < b.text ? -1 : 1
    );
});
/** Это всё набор колбэков для компонента таблицы - фильтры */
const filterDepartment = (value: number, row: MegaplanUser) => row.department_id === value;
</script>

<style>
.rolesSettingsTable {
  width: 100%;
  display: flex;
  align-items: center;
  font-size: 18px;
  margin-top: 3%;
}

.searchLineContainer {
  display: flex;
  justify-content: center;
}

.searchLineInRolesSettings {
  display: flex;
  align-items: center;
  width: 55%;
  justify-content: space-evenly;
}

.searchLoupe {
  font-size: 23px;
}

.el-input {
  border: 1px solid #C0C4CC;
  border-radius: 5px;
}
</style>
