import { ItemsRequest, MegaplanUser, User, UserMode, WarehouseItem } from "./models";

import { AxiosInstance } from "axios";
import axios from "axios";
import qs from "qs";

class AppUser {
    id: number;
    name: string;
    position: string;
    department: any;
    avatar: {
    path: string;
  };
    userContact: { innertlf: string, office: string };
    constructor(
        id: number,
        name: string,
        position: string,
        department: any,
        avatar: any,
        userContact: { innertlf: string, office: string }
    ) {
        this.id = id;
        this.name = name;
        this.position = position;
        this.department = department;
        this.avatar = avatar;
        this.userContact = userContact;
    }
    static from(json: any) {
        return new AppUser(
            parseInt(json.id),
            json.name,
            json.position,
            json.department,
            json.avatar,
            json.userContact
        );
    }
}


class AppInfo {
    appUUID: string;
    megaplanDomain: string;
    role: UserMode;
    user: AppUser | null;
    tg_bot_name: string;
    constructor(
        appUUID = "",
        megaplanDomain = "",
        role = "customer",
        user: any = null,
        tg_bot_name = ""
    ) {
        this.appUUID = appUUID;
        this.megaplanDomain = megaplanDomain;
        this.role = role as UserMode;
        this.user = user ? AppUser.from(user) : null;
        this.tg_bot_name = tg_bot_name;
    }
    static from(json: any) {
        return new AppInfo(json.appUUID, json.megaplanDomain, json.role, json.user, json.tg_bot_name);
    }
}

class ServiceAPI {
    appInfo: AppInfo; // Данные приложения + пользователя
    http: AxiosInstance; // инстанс axios для http запросов
    authorized: boolean; // флаг авторизован юзер или нет
    constructor() {
        this.appInfo = new AppInfo();
        this.authorized = false;
        this.http = axios.create({
            baseURL: "/api/",
            timeout: 15000,
            paramsSerializer: (params: any) => {
                return qs.stringify(params, { indices: false, skipNulls: true });
            },
            timeoutErrorMessage: "Сервер не отвечает, попробуйте позже"
        });
    }
    get ApplicationUser() {
        return this.appInfo?.user;
    }

    get avatar() {
        return `${this.appInfo.megaplanDomain}/200x200${this.appInfo?.user?.avatar.path}`;
    }

    /** Аутентификация пользователя */
    async init(): Promise<boolean> {
        /**
     * 1. берем параметры мегаплана из URL
     * 2. Отправляем эти параметры на эндпоинт бэка
     * 3. В ответ получаем данные аутентификации юзера или ошибку
     */
        const params = qs.parse(location.search, { ignoreQueryPrefix: true });
        try {
            const response = await this.http.get("/init", { params, timeout: 5000 });
            this.appInfo = AppInfo.from(response.data);
            this.authorized = true;
            return this.authorized;
        } catch (err) {
            return Promise.reject(err);
        }
    }
    /** Получить список всех заявок */
    SelectItemsRequests(): Promise<Array<ItemsRequest>> {
        return this.http
            .get("/items_requests")
            .then(response => response.data.map(e => ItemsRequest.from(e)));
    }
    /** Получить список всех предметов в каталоге */
    SelectWarehouseItems(): Promise<Array<WarehouseItem>> {
        return this.http
            .get("/warehouse_items")
            .then((response) => response.data.map((e) => WarehouseItem.from(e)));
    }
    /** Создать заявку */
    CreateRequest(data: any) {
        return this.http.post("/create_request", data);
    }
    /** Создать новый предмет в каталоге */
    CreateWarehouseItem(data: WarehouseItem): Promise<Array<WarehouseItem>> {
        return this.http
            .post("/warehouse_items", data)
            .then((response) => response.data.map((e) => WarehouseItem.from(e)));
    }
    /** Изменить предмет из каталога */
    UpdateWarehouseItem(data: any): Promise<Array<WarehouseItem>> {
        return this.http
            .put("/warehouse_items", data)
            .then((response) => response.data.map((e) => WarehouseItem.from(e)));
    }
    /** Получить заявку */
    GetRequest(id: string | number): Promise<ItemsRequest> {
        return this.http
            .get(`/request/${id}`)
            .then((response) => ItemsRequest.from(response.data));
    }
    /** Изменить заявку */
    ChangeRequest(data: ItemsRequest): Promise<ItemsRequest> {
        return this.http
            .put(`/request/${data.id}`, data)
            .then((response) => ItemsRequest.from(response.data));
    }
    /** Удалить заявку */
    DeleteRequest(id: number) {
        return this.http.delete(`/request/${id}`).then(response => response.status === 200);
    }
    /** Изменить статус заявки, в ответ придет 201 */
    ChangeStatus(id: number, statusID: number) {
        return this.http.post(`/request/${id}/status`, { id: statusID });
    }
    /** Получить список всех пользователей мегаплана */
    SelectUsers(): Promise<Array<MegaplanUser>> {
        return this.http
            .get("/roles_settings")
            .then((response) => response.data.map((u) => MegaplanUser.from(u)));
    }
    /** Изменить роль пользователя */
    ChangeRole(user: MegaplanUser) {
        return this.http.post("/roles_settings", user);
    }
    /** Получить список возможных исполнителей (имеющие ролько юзеры) */
    GetAvailableExecutors() {
        return this.http
            .get("/executors")
            .then((response) => response.data.map((u) => User.from(u)));
    }
}

export default ServiceAPI;
