package store

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	errRequestNotFound = errors.New("заявка не найдена")
	errUnavailableRole = errors.New("недопустимая роль, возможные значения: customer, executor, chief, admin")
	errImageNotFound   = errors.New("image not found")
	ErrNotModified     = errors.New("not modified")
)

const (
	// CUSTOMER - заказчик
	CUSTOMER = "customer"
	// EXECUTOR - исполнитель
	EXECUTOR = "executor"
	// ADMIN - админ
	ADMIN = "admin"
)

// Contact - контакт инфо
type Contact struct {
	ContentType string      `json:"contentType"`
	Type        string      `json:"type"`
	Value       interface{} `json:"value"`
}

// Contacts - контактная информация
type Contacts struct {
	Office      string `json:"office"`
	Department  string `json:"department"`
	Directorate string `json:"directorate"`
	PhoneNumber string `json:"innertlf"`
}

// User - пользователь
type User struct {
	ID          uint64    `json:"id"`          // ID
	FIO         string    `json:"fio"`         // ФИО полностью
	Shortname   string    `json:"shortname"`   // ФИО коротко
	Avatar      *string   `json:"avatar"`      // путь до аватарки юзера
	ContactInfo []Contact `json:"contactInfo"` // контактная информация
	Contacts    *Contacts `json:"contacts"`    // данные из телефонного справочника
}

// MegaplanUser - расширенный профиль пользователя
type MegaplanUser struct {
	User                   // встраивание от User
	DepartmentID    uint64 `json:"department_id"`    // ID отдела
	DepartmentLabel string `json:"department_label"` // Название отдела
	Position        string `json:"position"`         // Должность
	Role            string `json:"role"`             // Роль пользователя
}

// Status - статус
type Status struct {
	ID    uint64 `json:"id"`    // ID
	Label string `json:"label"` // Название статуса
}

// JornaRow - запись журнала
type JornaRow struct {
	User    User   `json:"user"`    // Пользователь
	Status  Status `json:"status"`  // Статус
	Changed string `json:"changed"` // дата изменения стокой DD.MM.YYYY HH24:MI
}

// ItemsRequest - заявка на выдачу
type ItemsRequest struct {
	ID               uint64          `json:"id"`                  // ID заявки
	Creator          *User           `json:"creator"`             // Реальный создатель
	Customer         User            `json:"customer"`            // Заказчик
	MobNumber        string          `json:"mob_number"`          // Мобильный номер
	OfficeNumber     string          `json:"office_number"`       // Номер кабинета
	Status           Status          `json:"status"`              // Статус заявки
	Executor         *User           `json:"executor"`            // Исполнитель
	Postponed        DateTime        `json:"postponed"`           // Дата до которой отложена заявки
	DepositionReason string          `json:"deposition_reason"`   // Причина отсрочки
	Refused          bool            `json:"refused"`             // Отказано или нет
	RefusedReason    string          `json:"refused_reason"`      // Причина отказа
	CustomerComment  string          `json:"customer_comment"`    // Комментарий заказчика
	ExecutorComment  string          `json:"executor_comment"`    // Комментарий исполнителя
	WarehouseItems   []WarehouseItem `json:"warehouse_items"`     // Позиции заказа из справочника
	Journal          []JornaRow      `json:"journal"`             // Журнал перехода статусов
	ExcutorMobNumber string          `json:"executor_mob_number"` // моб.телефон исполнителя
	IssuedComment    string          `json:"issued_comment"`      // комментарий к выдаче
	ReturnComment    string          `json:"return_comment"`      // комментарий возврата в работу
	BucketSize       uint64          `json:"bucket_size"`         // Размер корзины заказа
	LastAction       time.Time       `json:"last_action"`         // дата и время последнего изменения
}

// SetAvatarDomain - составить полный путь
func (ir *ItemsRequest) SetAvatarDomain(domain string) {
	if ir.Customer.Avatar != nil {
		ap := domain + *ir.Customer.Avatar
		ir.Customer.Avatar = &ap
	}
	if ir.Executor != nil && ir.Executor.Avatar != nil {
		ap := domain + *ir.Executor.Avatar
		ir.Executor.Avatar = &ap
	}
}

// Scan - парсинг ответа БД
func (ir *ItemsRequest) Scan(row pgx.Row) error {
	return row.Scan(&ir.ID,
		&ir.Customer,
		&ir.Creator,
		&ir.MobNumber,
		&ir.OfficeNumber,
		&ir.Status,
		&ir.Executor,
		&ir.Postponed,
		&ir.DepositionReason,
		&ir.Refused,
		&ir.RefusedReason,
		&ir.CustomerComment,
		&ir.ExecutorComment,
		&ir.WarehouseItems,
		&ir.Journal,
		&ir.ExcutorMobNumber,
		&ir.IssuedComment,
		&ir.ReturnComment,
		&ir.BucketSize,
		&ir.LastAction)
}

// AllIssued - проверка что все предметы выданы
func (ir ItemsRequest) AllIssued() bool {
	for i := range ir.WarehouseItems {
		if !ir.WarehouseItems[i].Issued {
			return false
		}
	}
	return true
}

// WarehouseItemsID - ID предметов из заказа
func (ir ItemsRequest) WarehouseItemsID() []uint64 {
	var ids = make([]uint64, len(ir.WarehouseItems))
	for i := range ir.WarehouseItems {
		ids[i] = ir.WarehouseItems[i].ID
	}
	return ids
}

// ExecutorID - ID исполнителя
func (ir ItemsRequest) ExecutorID() *uint64 {
	if ir.Executor == nil {
		return nil
	}
	return &ir.Executor.ID
}

var (
	errZeroPotponed       = errors.New(`для статуса "Отложено" должна быть установлена дата`)
	errDepositionReason   = errors.New(`для статуса "Отложено" должна быть заполнена причина отсрочки исполнения`)
	errEmptyRefusedReason = errors.New(`для статуса "Отказано" должно быть заполнено поле причины отказа`)
	errRequestEmptyBucket = errors.New(`в заявке не указаны позиции для заказа`)
	errUnknownFileType    = errors.New("неизвестный тип файла")
)

// Vlidate - валидация заявки
func (ir ItemsRequest) Vlidate() error {
	// Отложено - должна быть дата до которой отложена заявка + причина
	if ir.Status.ID == 4 {
		if ir.Postponed.IsZero() {
			return errZeroPotponed
		}
		if len(ir.DepositionReason) == 0 {
			return errDepositionReason
		}
	}
	// Отказано - должна быть заполнена причина
	if ir.Status.ID == 5 && len(ir.RefusedReason) == 0 {
		return errEmptyRefusedReason
	}
	if len(ir.WarehouseItems) == 0 {
		return errRequestEmptyBucket
	}
	for i := range ir.WarehouseItems {
		if ir.WarehouseItems[i].Quantity == 0 {
			return fmt.Errorf("для позиции \"%s\" указано количество 0", ir.WarehouseItems[i].Label)
		}
	}
	return nil
}

// WarehouseItem - итем из справочника
type WarehouseItem struct {
	ID              uint64           `json:"id"`                         // ID
	Label           string           `json:"label"`                      // Название предмета
	Unit            string           `json:"unit"`                       // Единица измерений
	Quantity        uint64           `json:"quantity"`                   // Количество
	Issued          bool             `json:"issued"`                     // Выдан или нет
	PhotoB64        string           `json:"photo_b64"`                  // фотография в base64
	Deleted         bool             `json:"deleted"`                    // Удален
	Remains         int64            `json:"remains"`                    // Остаток
	QuantityIssued  uint64           `json:"quantity_issued"`            // файкт выдано
	QuantityReserve *int64           `json:"quantity_reserve,omitempty"` // Резерв
	RemainsLimits   map[string]int64 `json:"remains_limits,omitempty"`   // Лимиты остатка
}

// TranscodingImage - преобразование фото + сжатие
func (wi *WarehouseItem) TranscodingImage() error {
	parts := strings.SplitN(wi.PhotoB64, ",", 2)
	if len(parts) < 2 {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return err
	}
	var outBuf bytes.Buffer
	switch parts[0] {
	case "data:image/png;base64":
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return err
		}
		if err := jpeg.Encode(&outBuf, img, &jpeg.Options{Quality: 50}); err != nil {
			return err
		}
	case "data:image/jpeg;base64":
		img, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil {
			return err
		}
		if err := jpeg.Encode(&outBuf, img, &jpeg.Options{Quality: 50}); err != nil {
			return err
		}
	default:
		return errUnknownFileType
	}
	wi.PhotoB64 = strings.Join([]string{parts[0], base64.StdEncoding.EncodeToString(outBuf.Bytes())}, ",")
	return nil
}

// NotifiedInfo - информация для письма
type NotifiedInfo struct {
	RequestID        uint64
	RecipientEmail   string
	StatusID         uint64
	StatusLabel      string
	Customer         string
	Exeutor          string
	PostponedDate    string
	DepositionReason string
	RefusedReason    string
	IssuedComment    string
}

// TextBody - содержание уведомления
func (ni NotifiedInfo) TextBody(domain string) (text string) {
	switch ni.StatusID {
	case 4:
		// Отложено
		text = fmt.Sprintf("Ваша заявка на канцелярскую продукцию https://%s/requests#%d была отложена до %s. %s указал причину: %s",
			domain,
			ni.RequestID,
			ni.PostponedDate,
			ni.Exeutor,
			ni.DepositionReason)
	case 5:
		// Отказано
		text = fmt.Sprintf("Вам было отказано в заявке на канцелярскую продукцию https://%s/requests#%d. %s указал причину: %s",
			domain,
			ni.RequestID,
			ni.Exeutor,
			ni.RefusedReason)
	case 6:
		// Выдано
		text = fmt.Sprintf("%s выполнил заявку на канцелярскую продукцию https://%s/requests#%d\nРешение по заявке: %s",
			ni.Exeutor,
			domain,
			ni.RequestID,
			ni.IssuedComment)
	}
	return
}

type RequestItemPDF struct {
	N              int    `json:"n"`
	Label          string `json:"label"`
	QuantityIssued int64  `json:"quantity_issued"`
	Unit           string `json:"unit"`
}

type RequestDataPDF struct {
	ID               uint64           `json:"id"`
	Created          string           `json:"created"`
	Customer         string           `json:"customer"`
	CustomerFullname string           `json:"customer_fullname"`
	TLF              string           `json:"tlf"`
	OfficeNumber     string           `json:"office_number"`
	Department       string           `json:"department"`
	CustomerComment  string           `json:"customer_comment"`
	Executor         string           `json:"executor"`
	Items            []RequestItemPDF `json:"items"`
}

type ImageCache struct {
	Filename     string
	LastModified string
	ETag         string
	buff         []byte
	io.WriterTo
}

func (ic *ImageCache) setEtag(b []byte) error {
	h := fnv.New128a()
	if _, err := h.Write(ic.buff); err != nil {
		return err
	}
	ic.ETag = strings.Join([]string{`"`, hex.EncodeToString(h.Sum(nil)), `"`}, "")
	return nil
}

func (ic *ImageCache) SetBuffer(b []byte) {
	ic.buff = b
	ic.setEtag(ic.buff)
}

func (ic *ImageCache) parseBase64image(s string) error {
	parts := strings.SplitN(s, ",", 2)
	if len(parts) < 2 {
		return errImageNotFound
	}
	b, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return err
	}
	ic.buff = b
	return ic.setEtag(ic.buff)
}

func (ic *ImageCache) parseTime(t time.Time) {
	ic.LastModified = t.Format(time.RFC1123)
}

func (ic ImageCache) String() string {
	return fmt.Sprintf("%s %s %d", ic.Filename, ic.ETag, len(ic.buff))
}

// WriteTo - io.WriteTo
func (ic ImageCache) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write(ic.buff)
	return int64(n), err
}

func (ic ImageCache) WriteResponse(w http.ResponseWriter) {
	w.Header().Add("Last-Modified", ic.LastModified)
	w.Header().Add("Content-Length", strconv.Itoa(len(ic.buff)))
	w.Header().Add("ETag", ic.ETag)
	w.WriteHeader(http.StatusOK)
	w.Write(ic.buff)
}

func (ic ImageCache) CompareLastModified(lmReq string) bool {
	t1, err := time.Parse(time.RFC1123, lmReq)
	if err != nil {
		return false
	}
	t2, err := time.Parse(time.RFC1123, ic.LastModified)
	if err != nil {
		return false
	}
	return t1.Compare(t2) == 0
}

type JournalWarehouse struct {
	EventTime      time.Time `json:"event_time"`              // дата и время события
	EventID        string    `json:"event_id"`                // ID события
	ItemID         uint64    `json:"item_id,omitempty"`       // ID предмета
	QuantityBefore int64     `json:"quantity_before"`         // Кол-во до
	QuantityAfter  int64     `json:"quantity_after"`          // Кол-во после
	EventUserID    int64     `json:"event_user_id,omitempty"` // ID пользователя (0 если сервис)
	EventType      string    `json:"event_type"`              // типа события (manual - ручное, auto - сервис)
	User           struct {
		ID        uint64 `json:"id"`        // ID пользователя (0 если сервис)
		Shortname string `json:"shortname"` // ФИО пользователя или сервис
	} `json:"user"` // Пользователь совершивший изменение
}
