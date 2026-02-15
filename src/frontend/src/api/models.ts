import dayjs from "dayjs";
import { Dayjs } from "dayjs";

const humanDateFormat = "DD.MM.YYYY";
const humanDateTimeFormat = "DD.MM.YYYY HH.mm";
const formatRFC1123 = "YYYY-MM-DDTHH:mm:ss.SSSZ";


/* eslint-disable */
enum UserMode {
  CUSTOMER = "customer",
  EXECUTOR = "executor",
  ADMIN = "admin",
}
/* eslint-enable */

type RemainsLimits = {
    low: number;
    high: number;
}

type RemainsLimitLabel = "low" | "middle" | "high"

/** Предмет из каталога */
class WarehouseItem {
    /** ID редмета */
    id: number | null;
    /** название */
    label: string;
    /** единица измерения */
    unit: string;
    /** количество */
    quantity: number;
    /** флаг - выдан или нет */
    issued: boolean;
    /** факт выдано */
    quantity_issued: number;
    /** фото в base64 */
    photo_b64: string;
    /** флаг - удален или нет */
    deleted: boolean;
    isChecked: boolean;
    /** Остаток */
    remains: number;
    /** Резерв */
    quantity_reserve?: number;
    /** Лимиты по остатку */
    remains_limits: RemainsLimits;
    constructor(
        id: number | null,
        label: string,
        unit: string,
        quantity = 0,
        issued = false,
        quantity_issued = 0,
        deleted = false,
        photo_b64 = "",
        remains = 0,
        quantity_reserve,
        remains_limits: RemainsLimits
    ) {
        this.id = id;
        this.label = label;
        this.unit = unit;
        this.quantity = quantity;
        this.issued = issued;
        this.quantity_issued = quantity_issued;
        this.photo_b64 = photo_b64;
        this.deleted = deleted;
        this.isChecked = false;
        this.remains = remains;
        this.quantity_reserve = quantity_reserve;
        this.remains_limits = remains_limits;
    }
    static from(json: any) {
        return new WarehouseItem(
            json.id,
            json.label,
            json.unit,
            json.quantity,
            json.issued,
            json.quantity_issued,
            json.deleted,
            json.photo_b64,
            json.remains,
            json.quantity_reserve,
            json.remains_limits
        );
    }
    static default() {
        return new WarehouseItem(0, "", "", 0, false, 0, false, "", 0, undefined, {high:0, low:0});
    }
    /** уровень лимита в виде строки */
    get LimitLavel(): RemainsLimitLabel {
        if (this.RemainWithReserve <= this.remains_limits.low) {
            return "low";
        } else if (this.RemainWithReserve > this.remains_limits.low && this.RemainWithReserve < this.remains_limits.high) {
            return "middle";
        } else {
            return "high";
        }
    }
    /**
     * Остаток с учетом резерва.
     * Всегда возвращает значение >= 0
     */
    get RemainWithReserve() {
        const rwr = this.remains - (this.quantity_reserve??0);
        return rwr < 0 ? 0 : rwr;
    }
    /** Максимальное кол-во которое можно заказать */
    get QuantityMaxLimit() {
        if (this.RemainWithReserve > 0 && this.RemainWithReserve >= this.quantity) {
            return this.RemainWithReserve;
        } else if (this.RemainWithReserve > 0 && this.RemainWithReserve < this.quantity){
            return this.quantity;
        } else {
            return Infinity;
        }
    }
    /** Минимальное кол-во которое можно выдать */
    get QuantityMinLimit() {
        return Math.min(this.remains, this.quantity);
    }
}

/** Пользователь, базовая сущность */
class User {
    /** ID */
    id: number;
    /** ФИО полностью */
    fio: string;
    /** Фамилия И.О. */
    shortname: string;
    /** аватарка */
    avatar: string;
    constructor(
        id: number,
        fio: string,
        shortname: string,
        avatar: string | null
    ) {
        this.id = id;
        this.fio = fio;
        this.shortname = shortname;
        this.avatar = avatar ? avatar.replace("/attach", "/200x200/attach") : "";
    }
    static from(json: any) {
        return new User(json.id, json.fio, json.shortname, json.avatar);
    }
}

/** Пользователя расширенный как мегаплановский */
class MegaplanUser extends User {
    /** ID отдела */
    department_id: number;
    /** Название отдела */
    department_label: string;
    /** Должность */
    position: string;
    /** является исполнителем */
    is_executor: boolean;
    /** является админом */
    is_admin: boolean;
    /** Роль пользователя */
    role: string;
    constructor(
        id: number,
        fio: string,
        shortname: string,
        avatar: string,
        department_id: number,
        department_label: string,
        position: string,
        is_executor: boolean,
        is_admin: boolean,
        role: string
    ) {
        super(id, fio, shortname, avatar);
        this.department_id = department_id;
        this.department_label = department_label;
        this.position = position;
        this.is_executor = is_executor;
        this.is_admin = is_admin;
        this.role = role;
    }
    static from(json: any) {
        return new MegaplanUser(
            json.id,
            json.fio,
            json.shortname,
            json.avatar,
            json.department_id,
            json.department_label,
            json.position,
            json.is_executor,
            json.is_admin,
            json.role
        );
    }
}

/** Статус заявки */
class Status {
    /** ID */
    id: number;
    /** Название статуса */
    label: string;
    constructor(id: number, label: string) {
        this.id = id;
        this.label = label;
    }
    static from(json: any) {
        return new Status(json.id, json.label);
    }
}

/** Журнал изменений в заявке, запись журнала, строка */
class JournalRow {
    /** Юзер который сделал изменение */
    user: User;
    /** Статус на который переведена заявка */
    status: Status;
    /** Дата и время изменения */
    changed: Dayjs;
    constructor(user: User, status: Status, changed: Dayjs) {
        this.user = user;
        this.status = status;
        this.changed = changed;
    }
    static from(json: any) {
        return new JournalRow(
            User.from(json.user),
            Status.from(json.status),
            dayjs(json.changed)
        );
    }
    get Changed() {
        return this.changed.format(humanDateTimeFormat);
    }
    get ChangedUnix() {
        return this.changed.unix();
    }
}

/** Правила взаимодействия для пользователя*/

type CapabilitiesRules = {
  /** пользователь может сохранять изменения */
  CanSaveForm: boolean;
  /** пользователь может взять заявку в работу */
  CanGetInWork: boolean;
  /** пользователь может отказать, отложить заявку, выдать + может редактировать поля в "выдано" */
  CanIssued: boolean;
  /** пользователь может просматривать комментарий исполнителя */
  CanSeeExecutorComment: boolean;
  /** пользователь может редактировать комментарий исполнителя */
  CanСhangeExecutorComment: boolean;
  /** пользователь видит поле "выдано" */
  CanSeeResult: boolean;
  /** пользователь может редактировать контактные данные*/
  CanEditBucket: boolean;
  /** пользователь может редактировать позиции из каталога, может отправить заявку */
  CanAddItem: boolean;
  /** пользователь может вернуть заявку в работу*/
  CanReturnInWork: boolean;
  /** при возврате заявки в работу пользователь может видеть причину возврата*/
  CanSeeReturnComment: boolean;
};

/** Заявка */
class ItemsRequest {
    /** ID */
    id: number;
    /** заказчик */
    customer: User;
    /** реальный создатель заявки */
    creator: User | null;
    /** Мобильный номер заказчика */
    mob_number: string;
    /** Мобильный номер исполнителя */
    executor_mob_number: string;
    /** Номер кабинета */
    office_number: string;
    /** Статус заявки */
    status: Status;
    /** Исполнитель */
    executor: User | null;
    /** Отложено до какой даты */
    postponed: Dayjs | null;
    /** Причина почему отложена заявка */
    deposition_reason: string;
    /** Флаг - отклонена */
    refused: boolean;
    /** Причина почему отклонена заявка */
    refused_reason: string;
    /** Причина почему отклонена заявка */
    issued_comment: string;
    /** Причина возврата заявки в работу */
    return_comment: string;
    /** Комментарий заказчика */
    customer_comment: string;
    /** Комментарий исполнителя */
    executor_comment: string;
    /** Список предметов из каталога, который выбраны в заявке */
    warehouse_items: Array<WarehouseItem>;
    /** Список предметов вне каталога, который указал пользователь */
    journal: Array<JournalRow>;
    /** Размер корзины заказа */
    bucket_size: number;
    /** Дата и время последнего действия */
    last_action: Dayjs;
    constructor(
        id: number,
        customer: User,
        creator: User|null,
        mob_number: string,
        executor_mob_number: string,
        office_number: string,
        status: Status,
        executor: User | null,
        postponed: Dayjs | null,
        deposition_reason: string,
        refused: boolean,
        refused_reason: string,
        issued_comment: string,
        return_comment: string,
        customer_comment: string,
        executor_comment: string,
        warehouse_items: Array<WarehouseItem>,
        journal: Array<JournalRow> = [],
        bucket_size: number,
        last_action: Dayjs
    ) {
        this.id = id;
        this.customer = customer;
        this.creator = creator;
        this.mob_number = mob_number;
        this.executor_mob_number = executor_mob_number;
        this.office_number = office_number;
        this.status = status;
        this.executor = executor;
        this.postponed = postponed;
        this.deposition_reason = deposition_reason;
        this.refused = refused;
        this.refused_reason = refused_reason;
        this.issued_comment = issued_comment;
        this.return_comment = return_comment;
        this.customer_comment = customer_comment;
        this.executor_comment = executor_comment;
        this.warehouse_items = warehouse_items
            ? warehouse_items.map((item) => WarehouseItem.from(item))
            : [];
        this.journal = journal;
        this.bucket_size = bucket_size;
        this.last_action = last_action;
    }
    static from(json: any) {
        return new ItemsRequest(
            json.id,
            User.from(json.customer),
            json.creator?User.from(json.creator):null,
            json.mob_number,
            json.executor_mob_number,
            json.office_number,
            Status.from(json.status),
            json.executor ? User.from(json.executor) : null,
            json.postponed ? dayjs(json.postponed) : null,
            json.deposition_reason,
            json.refused,
            json.refused_reason,
            json.issued_comment,
            json.return_comment,
            json.customer_comment,
            json.executor_comment,
            json.warehouse_items,
            json.journal.length ? json.journal.map((j) => JournalRow.from(j)) : [],
            json.bucket_size,
            dayjs(json.last_action)
        );
    }
    toJSON() {
        return {
            ...this,
            postponed: this.postponed?.format(formatRFC1123),
            last_action: this.last_action.format(formatRFC1123)
        };
    }

    /** Читабельный вид last_action - дата время последнего действия */
    get LastAction() {
        return this.last_action.format(humanDateTimeFormat);
    }

    /** Текущий статус в читаемом виде */
    get StatusLabel() {
        return this.status.label;
    }
    /** Отклонена или нет в читаемом виде */
    get RefusedLabel() {
        return this.refused ? "Да" : "Нет";
    }
    /** Имя заказчика */
    get CustomerName() {
        return this.customer.shortname;
    }
    /** Имя исполнителя */
    get ExecutorName() {
        return this.executor ? this.executor.shortname : "не назначен";
    }
    /** Дата до которой отложена в виде Date, а не Dayjs для компонента */
    get Postponed() {
        return this.postponed ? this.postponed.toDate() : null;
    }
    /** Применение даты и преобразование в Dayjs */
    set Postponed(value: Date | null) {
        if (value !== null) {
            this.postponed = dayjs(value);
        } else {
            this.postponed = null;
        }
    }
    /** Дублирование для геттера для сеттера */
    get Refused() {
        return this.refused;
    }
    /** При изменении статуса на "отклонена" нужно менять значения и других полей - статус, причина, дата отлж.
   * Т.к. если заявка отменена, то она не может быть одновременно отложена.
   * Так же если она отклонена, то меняем и статус помимо флага.
   */
    set Refused(value: boolean) {
        if (value === false) {
            this.postponed = null;
        } else if (value === true) {
            this.refused = true;
            this.postponed = null;
        }
    }
    /** дата до которой отложено в форматированном виде */
    get PostponedLabel() {
        return this.postponed ? this.postponed.format(humanDateFormat) : "";
    }
    /** В статусе "Черновик" */
    get IsDraft() {
        return this.status.id === 1;
    }

    /** Список столбцов для таблицы
   */
    static TableFieldsList() {
        return [
            { label: "ID", prop: "id", show: true, width: 50 },
            { label: "Заказчик", prop: "CustomerName", show: true, width: 150 },
            { label: "Мобильный номер", prop: "mob_number", show: true, width: 200 },
            {
                label: "Номер кабинета",
                prop: "office_number",
                show: true,
                width: 200
            },
            { label: "Статус", prop: "StatusLabel", show: true, width: 100 },
            { label: "Исполнитель", prop: "ExecutorName", show: true, width: 150 },
            { label: "Отложено до", prop: "PostponedLabel", show: true, width: 100 },
            {
                label: "Причина, почему заявка была отложена",
                prop: "deposition_reason",
                show: true,
                width: 200
            },
            { label: "Отказано", prop: "RefusedLabel", show: true, width: 100 },
            {
                label: "Причина отказа",
                prop: "refused_reason",
                show: true,
                width: 200
            },
            {
                label: "Комментарий заказчика",
                prop: "customer_comment",
                show: true,
                width: 200
            },
            {
                label: "Комментарий исполнителя",
                prop: "executor_comment",
                show: true,
                width: 200
            }
        ];
    }
    /** валидация корзины заказа из справочника */
    validateWarehouseBucket() {
        if (this.warehouse_items.length === 0) return true;
        return this.warehouse_items.every(
            (item) => item.id !== null && item.quantity > 0
        );
    }
    /** валидациях двух корзин */
    validateBucket() {
        if (this.warehouse_items.length === 0)
            return false;
        return this.validateWarehouseBucket();
    }
    /** Генерация правил взаимодействия с заявкой для пользователя*/
    static GetCapabilitiesRules(
        um: UserMode,
        userID: number | null,
        ir: ItemsRequest | null
    ): CapabilitiesRules {
        const cr: CapabilitiesRules = {
            CanSaveForm: false,
            CanGetInWork: false,
            CanSeeResult: false,
            CanIssued: false,
            CanSeeExecutorComment: false,
            CanСhangeExecutorComment: false,
            CanEditBucket: false,
            CanAddItem: false,
            CanReturnInWork: false,
            CanSeeReturnComment: false
        };
        if (userID === null || ir === null) return cr;
        const isOwner = ir.customer.id === userID;
        const isDraft = ir.status.id === 1;
        const isExecutor = um === UserMode.EXECUTOR;
        const isCustomer = um === UserMode.CUSTOMER;
        const isAdmin = um === UserMode.ADMIN;

        /***
     * Заказчик + пользователь является создателем заявки + заявка в статусе "черновик"
     * Исполнитель + пользователь является создателем заявки + заявка в статусе "черновик"*/
        if (
            (isCustomer && isOwner && isDraft) ||
            (isExecutor && isOwner && isDraft) ||
            (isAdmin && isOwner && isDraft)
        ) {
            cr.CanEditBucket = true;
        }

        /***
     * Заказчик + пользователь является создателем заявки + заявка в статусе "черновик"
     * Исполнитель + пользователь является создателем заявки + заявка в статусе "черновик"
     * Админ + заявка в статусе "черновик"*/
        if (
            (isCustomer && isOwner && isDraft) ||
            (isExecutor && isOwner && isDraft) ||
            (isAdmin && isDraft)
        ) {
            cr.CanAddItem = true;
        }

        /**
     * Заказчик + пользователь создатель заявки + заявка в статусе "черновик"
     * Исполнитель + заявка не в статусе "черновик" + статус заявки не "новая"
     * Админ + заявка не в статусе "черновик" + статус заявки не "новая"
     */
        if (
            (isCustomer && isOwner && isDraft) ||
            (isExecutor && !isDraft && ir.status.id !== 2) ||
            (isAdmin && !isDraft && ir.status.id !== 2) ||
            (isAdmin && isOwner && isDraft) ||
            (isExecutor && isOwner && isDraft)
        ) {
            cr.CanSaveForm = true;
        }

        /**
     * Исполнитель + заявка в статусе "новая"
     * Админ + заявка в статусе "новая"
     */
        if ((isExecutor && ir.status.id === 2) || (isAdmin && ir.status.id === 2)) {
            cr.CanGetInWork = true;
        }

        /**
     * Исполнитель + статус "в работе"
     * Админ + статус "в работе"
     */
        if ((isExecutor && ir.status.id === 3) || (isAdmin && ir.status.id === 3)) {
            cr.CanIssued = true;
        }

        /**
     * Исполнитель + статус заявки от "в работе" и не "Отказано"
     * Админ + статус заявки от "в работе" и не "Отказано"
     */
        if (
            (isCustomer && isOwner && ir.status.id === 4) ||
            ir.status.id === 6 ||
            (isExecutor && ir.status.id >= 3 && ir.status.id !== 5) ||
            (isAdmin && ir.status.id >= 3 && ir.status.id !== 5)
        ) {
            cr.CanSeeResult = true;
        }

        /* Исполнитель + статус не менее, чем "в работе"
     * Админ + статус не менее, чем "в работе"
     */
        if ((isExecutor && ir.status.id > 2) || (isAdmin && ir.status.id > 2)) {
            cr.CanSeeExecutorComment = true;
        }

        /* Исполнитель или админ */
        if (isExecutor || isAdmin) {
            cr.CanСhangeExecutorComment = true;
        }

        /**
     * Заказчик + заявка в статусе "Выдано"
     * Исполнитель + статус заявки больше в статусе "в работе"
     * Админ + статус заявки больше в статусе "в работе"
     */
        if (
            (isCustomer && ir.status.id === 6) ||
            (isExecutor && ir.status.id > 3 && ir.status.id !== 5) ||
            (isAdmin && ir.status.id > 3 && ir.status.id !== 5)
        ) {
            cr.CanReturnInWork = true;
        }
        /**
     * Заказчик + заявку вернули в статус "в работе"
     * Исполнитель + заявку вернули в статус "в работе"
     * Админ + заявку вернули в статус "в работе"
     */
        if (
            (isCustomer && ir.status.id === 3 && ir.return_comment.length) ||
            (isExecutor && ir.status.id === 3 && ir.return_comment.length) ||
            (isAdmin && ir.status.id === 3 && ir.return_comment.length)
        ) {
            cr.CanSeeReturnComment = true;
        }
        return cr;
    }
}

export {
    User,
    MegaplanUser,
    WarehouseItem,
    ItemsRequest,
    UserMode,
    type CapabilitiesRules,
    type RemainsLimits,
    type RemainsLimitLabel
};
