package server

import (
	"errors"
	"fmt"
	"inventory_control/store"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// InitHandler - точка входа для SPA - авторизация, получение конфигурации с бэка
func (app *Application) InitHandler(w http.ResponseWriter, r *http.Request) {
	type applicationInfo struct {
		Domain    string       `json:"megaplanDomain"`
		UUID      string       `json:"appUUID"`
		TgBotName string       `json:"tg_bot_name"`
		Role      string       `json:"role"`
		User      *UserProfile `json:"user"`
	}
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil || profile == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	app.db.MatchContacts(ctx, profile.UserID, &profile.UserContact)
	Jsonify(w, applicationInfo{
		Domain:    app.cnf.Megaplan.Domain,
		UUID:      app.cnf.Megaplan.UUID,
		TgBotName: app.cnf.TGBOT.Name,
		User:      profile,
		Role:      app.db.GetUserRoles(ctx, profile.UserID)},
		http.StatusOK)
}

// ItemsRequests - список заявок
func (app *Application) ItemsRequests(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	var selectByUsersID = make([]uint64, 0, 1)
	if role := app.db.GetUserRoles(ctx, profile.UserID); role == store.CUSTOMER {
		selectByUsersID = append(selectByUsersID, profile.UserID)
	}
	if data, err := app.db.SelectItemsRequests(ctx, profile.UserID, selectByUsersID...); err != nil {
		Jsonify(w, err, http.StatusBadRequest)
	} else {
		for i := range data {
			data[i].SetAvatarDomain(app.cnf.Megaplan.Domain)
		}
		Jsonify(w, &data, http.StatusOK)
	}
}

// WarehouseItems - список итемов из справочника
func (app *Application) WarehouseItems(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil || profile == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role := app.db.GetUserRoles(ctx, profile.UserID)
	switch r.Method {
	case http.MethodGet:
		if data, err := app.db.SelectWarehouseItems(ctx); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, data, http.StatusOK)
		}
	case http.MethodPost:
		if role == store.CUSTOMER {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var wi store.WarehouseItem
		if err := JSONLoad(r.Body, &wi); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if err := app.db.InsertWarehouseItem(ctx, wi); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if data, err := app.db.SelectWarehouseItems(ctx); err != nil {
			app.ssep.WriteMessage(EventSSE{
				ID:        strconv.Itoa(int(time.Now().Unix())),
				EventType: "message",
				Data:      "wh",
			})
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, data, http.StatusOK)
		}
	case http.MethodPut, http.MethodDelete:
		if role == store.CUSTOMER {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var wi store.WarehouseItem
		if err := JSONLoad(r.Body, &wi); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if err := app.db.UpdateWarehouseItem(ctx, profile.UserID, wi); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if data, err := app.db.SelectWarehouseItems(ctx); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, &data, http.StatusOK)
			app.ssep.WriteMessage(EventSSE{
				ID:        strconv.Itoa(int(time.Now().Unix())),
				EventType: "message",
				Data:      "wh",
			})
			go app.reloadCache()
		}
	}
}

// CreateRequest - создать заказ
func (app *Application) CreateRequest(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	user, err := app.readContextValue(ctx)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	var ir store.ItemsRequest
	if err := JSONLoad(r.Body, &ir); err != nil {
		Jsonify(w, err, http.StatusBadRequest)
	} else {
		if requestID, err := app.db.InsertRequest(ctx, &ir, user.UserID); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, requestID, http.StatusCreated)
			go app.NotifyAboutRequest(ir.ID)
			if ir.Status.ID >= 2 {
				app.ssep.WriteMessage(EventSSE{
					ID:        strconv.Itoa(int(time.Now().Unix())),
					EventType: "message",
					Data:      fmt.Sprintf("req::create::%d", ir.ID),
				})
			}
		}
	}
}

// Request - заявка
func (app *Application) Request(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	idStr, ok := mux.Vars(r)["id"]
	if !ok {
		Jsonify(w, errors.New("request ID not found"), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	user, err := app.readContextValue(ctx)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if ir, err := app.db.SelectItemsRequest(ctx, id); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			ir.SetAvatarDomain(app.cnf.Megaplan.Domain)
			Jsonify(w, &ir, http.StatusOK)
		}
	case http.MethodPut:
		var ir store.ItemsRequest
		if err := JSONLoad(r.Body, &ir); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if err := app.db.UpdateRequest(ctx, ir, user.UserID); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		ir, err = app.db.SelectItemsRequest(ctx, id)
		if err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			ir.SetAvatarDomain(app.cnf.Megaplan.Domain)
			Jsonify(w, &ir, http.StatusCreated)
		}
		go app.NotifyAboutReturnInWork(ir, user.UserID)
		go app.NotifyAboutRequest(ir.ID)
		if ir.Status.ID >= 2 {
			app.ssep.WriteMessage(EventSSE{
				ID:        strconv.Itoa(int(time.Now().Unix())),
				EventType: "message",
				Data:      fmt.Sprintf("req::update::%s", idStr),
			})
		}
	case http.MethodDelete:
		if err := app.db.DeleteRequest(ctx, id); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, "OK", http.StatusOK)
		}
	}
}

// ChangeStatus - изменение статуса
func (app *Application) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	idStr, ok := mux.Vars(r)["id"]
	if !ok {
		Jsonify(w, errors.New("request ID not found"), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	user, err := app.readContextValue(ctx)
	if err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	var s store.Status
	if err := JSONLoad(r.Body, &s); err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	if err := app.db.ChangeStatus(ctx, id, s.ID, user.UserID); err != nil {
		Jsonify(w, err, http.StatusBadRequest)
	} else {
		Jsonify(w, nil, http.StatusCreated)
		go app.NotifyAboutRequest(id)
		if s.ID >= 2 {
			app.ssep.WriteMessage(EventSSE{
				ID:        strconv.Itoa(int(time.Now().Unix())),
				EventType: "message",
				Data:      "req",
			})
		}
	}
}

// RolesSettings - управление доступом
func (app *Application) RolesSettings(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil || profile == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if role := app.db.GetUserRoles(ctx, profile.UserID); role != store.ADMIN {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if users, err := app.db.SelectUsers(ctx); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, &users, http.StatusOK)
		}
	case http.MethodPost:
		var mu store.MegaplanUser
		if err := JSONLoad(r.Body, &mu); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
		if err := app.db.ChangeRole(ctx, mu); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, nil, http.StatusCreated)
		}
	}
}

// AvailableExecutors - доступные исполнители, смена и полчение
func (app *Application) AvailableExecutors(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	switch r.Method {
	case http.MethodGet:
		executors, err := app.db.GetAvailableExecutors(ctx)
		if err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			Jsonify(w, &executors, http.StatusOK)
		}
	}
}

// TelegramBotWebHook - хэндлер обработки вебхука для телеграм бота
func (app *Application) TelegramBotWebHook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()
	if update, err := app.tgbot.HandleUpdate(r); err == nil {
		switch {
		case update.Message != nil:
			switch update.Message.Command() {
			case "start":
				if err := app.db.SaveChatID(ctx, update.Message.Chat.ID, true); err == nil {
					app.sendBotMessage(update.Message.Chat.ID, "Привет")
				} else {
					log.Println("ERROR SaveChatID:", err)
				}
			case "stop":
				if err := app.db.SaveChatID(ctx, update.Message.Chat.ID, false); err != nil {
					log.Println("ERROR SaveChatID:", err)
				}
			}
			fmt.Println("command:", update.Message.Command())
		case update.MyChatMember != nil:
			if update.MyChatMember.NewChatMember.Status == "kicked" {
				if err := app.db.SaveChatID(ctx, update.MyChatMember.Chat.ID, false); err != nil {
					log.Println("ERROR SaveChatID:", err)
				}
			}
		}
	} else {
		log.Println("ERROR TelegramBotWebHook.HandleUpdate:", err)
	}
	w.WriteHeader(http.StatusOK)
}

func (app *Application) GetImageFile(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	fileUUID, ok := params["fileUUID"]
	if !ok {
		Jsonify(w, nil, http.StatusNotFound)
		return
	}
	IfModifiedSince := r.Header.Get("If-Modified-Since")
	if value, ok := app.cache.Load(fileUUID); ok {
		ic := value.(store.ImageCache)
		if ic.CompareLastModified(IfModifiedSince) {
			w.WriteHeader(http.StatusNotModified)
		} else {
			ic.WriteResponse(w)
		}
		return
	}
	lm, b, err := app.db.GetImageFile(r.Context(), IfModifiedSince, fileUUID)
	if err != nil {
		if errors.Is(err, store.ErrNotModified) {
			w.WriteHeader(http.StatusNotModified)
		} else {
			Jsonify(w, err, http.StatusInternalServerError)
		}
	} else if len(b) == 0 {
		w.WriteHeader(http.StatusNotFound)
	} else {
		lm := lm.Format(time.RFC1123)
		w.Header().Add("Last-Modified", lm)
		w.Header().Add("Content-Length", strconv.Itoa(len(b)))
		w.WriteHeader(http.StatusOK)
		w.Write(b)
		ic := store.ImageCache{
			Filename:     fileUUID,
			LastModified: lm,
		}
		ic.SetBuffer(b)
		app.cache.Store(fileUUID, ic)
	}
}

func (app *Application) HandlerPDF(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	var requestID uint64
	var err error
	if value, ok := vars["id"]; ok && value != "" {
		requestID, err = strconv.ParseUint(value, 10, 64)
		if err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
	}
	w.Header().Add(headerContentType, "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := app.WriteRequestTemplate(r.Context(), w, requestID); err != nil {
		log.Println("ERROR WriteRequestTemplate:", err)
	}
}

func (app *Application) HandlerWarehouseItemImage(w http.ResponseWriter, r *http.Request) {
	type UploadPhoto struct {
		ItemID      uint64 `json:"item_id"`
		Base64image string `json:"photo_b64"`
	}
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil || profile == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role := app.db.GetUserRoles(ctx, profile.UserID)
	if role == store.CUSTOMER {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	var up UploadPhoto
	if err := JSONLoad(r.Body, &up); err != nil {
		Jsonify(w, err, http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPost:
		if filepath, err := app.db.SetImage(ctx, up.ItemID, up.Base64image); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			w.Header().Add(headerContentType, "text")
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(filepath))
			go app.reloadCache()
		}
	case http.MethodDelete:
		if err := app.db.DeleteImage(ctx, up.ItemID); err != nil {
			Jsonify(w, err, http.StatusBadRequest)
		} else {
			w.WriteHeader(http.StatusOK)
			go app.reloadCache()
		}
	}
}

func (app *Application) WarehouseItemsDownload(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	profile, err := app.readContextValue(ctx)
	if err != nil || profile == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	role := app.db.GetUserRoles(ctx, profile.UserID)
	if role == store.CUSTOMER {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Add(headerContentType, "application/octet-stream")
	w.Header().Add(headerCacheControl, noStore)
	w.WriteHeader(http.StatusOK)
	if err := app.db.DownloadWarehouseItemsXLSX(ctx, w); err != nil {
		log.Println("ERROR DownloadWarehouseItemsXLSX:", err)
	}
}

func (app *Application) HandlerJournalWarehouse(w http.ResponseWriter, r *http.Request) {
	var ctx = r.Context()
	var vars = mux.Vars(r)
	var itemID uint64
	var err error
	if value, ok := vars["id"]; ok && value != "" {
		itemID, err = strconv.ParseUint(value, 10, 64)
		if err != nil {
			Jsonify(w, err, http.StatusBadRequest)
			return
		}
	}
	if data, err := app.db.GetJournalWarehouseItem(ctx, itemID); err != nil {
		Jsonify(w, err, http.StatusInternalServerError)
	} else {
		Jsonify(w, data, http.StatusOK)
	}
}

func (app *Application) HandleSearchUser(w http.ResponseWriter, r *http.Request) {
	if users, err := app.db.SearchUser(r.Context(), r.URL.Query().Get("q")); err != nil {
		Jsonify(w, err, http.StatusInternalServerError)
	} else {
		Jsonify(w, users, http.StatusOK)
	}
}
