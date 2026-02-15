import { inject, ref } from "vue";

import { ItemsRequest } from "@/api/models";
import ServiceAPI from "@/api";

const catchErrorAlert = (reason: any) => alert(reason.response.data.error);

export const useTableData = () => {
    const api: ServiceAPI = inject("api", new ServiceAPI());
    const loading = ref(false); // флаг загрузки данных
    const tableData = ref<ItemsRequest[]>([]);

    const refresh = () => {
        loading.value = !loading.value;
        api
            .SelectItemsRequests()
            .then((data) => (tableData.value = data))
            .catch(catchErrorAlert)
            .finally(() => (loading.value = !loading.value));
    };
    return { tableData, refresh, loading };
};
