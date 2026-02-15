import { UserMode } from "@/api/models";
import { computed } from "vue";
import ServiceAPI from "@/api";

export const useUserMode = (api: ServiceAPI) => {
    const userMode = computed(() => {
        switch (api.appInfo.role) {
        case "executor":
            return UserMode.EXECUTOR;
        case "admin":
            return UserMode.ADMIN;
        default:
            return UserMode.CUSTOMER;
        }
    });
    //расчет текущей роли и возможностей
    const userCapabilities = computed(() => {
        return {
            canCreate: userMode.value === UserMode.CUSTOMER,
            isExecutor: userMode.value === UserMode.EXECUTOR,
            isAdmin: userMode.value === UserMode.ADMIN
        };
    });
    return { userMode, userCapabilities };
};
