package server

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"encoding/json"

	"github.com/stvoidit/megaplan"
)

var (
	// DefaultProfile - заглушка для дебага
	DefaultProfile = UserProfile{
		UserID:      1000129,
		FullName:    "Dev",
		CanLogin:    true,
		Department:  Department{ID: 1000130},
		UserContact: Contacts{Office: "123", PhoneNumber: "12345"},
		Avatar:      Avatar{Path: `/attach/SdfFileM_File/File/140/36/a123acb3dca615ead1f65ee95c9ed3ca.jpg/avatar_photo_2019-08-26_15-50-42.jpg`}}
	// ErrCookiesNotFound - не найдены куки в заголовке
	ErrCookiesNotFound = errors.New("coockiesNotFound")
)

type contextKey string // ключ контекста - должен быть производным от базового типа

// Avatar - аватар юзера
type Avatar struct {
	Path string `json:"path"`
}

// Contacts - контактная информация
type Contacts struct {
	Office      string `json:"office"`
	Department  string `json:"department"`
	Directorate string `json:"directorate"`
	PhoneNumber string `json:"innertlf"`
}

// UserProfile - cookies данные
type UserProfile struct {
	UserID      uint64     `json:"id,string"`
	FullName    string     `json:"name"`
	Position    string     `json:"position"`
	SessionID   string     `json:"sessionID"`
	CanLogin    bool       `json:"canLogin"`
	Department  Department `json:"department"`
	Avatar      Avatar     `json:"avatar"`
	UserContact Contacts   `json:"userContact"`
}

// Department - отдел пользователя
type Department struct {
	ID   int64  `json:"id,string"`
	Name string `json:"name"`
}

func (app Application) setCookies(w http.ResponseWriter, u *UserProfile) error {
	b, err := json.Marshal(u)
	if err != nil {
		return err
	}
	// зашифрованный данные для cookies
	encriptedValue, err := app.sg.Encrypt(b)
	if err != nil {
		return err
	}
	// const oneDayDuration = time.Hour * 24
	// cookies для бэка - данные о профиле
	cookies := http.Cookie{
		Path:     "/",
		Name:     string(app.contextKey),
		Value:    base64.RawStdEncoding.EncodeToString(encriptedValue),
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	}
	if !app.cnf.Debug {
		// в режиме продакшена добавляем и меняем флаги параметров cookies
		cookies.SameSite = http.SameSiteNoneMode
		cookies.Secure = true
		cookies.Domain = app.cnf.Srv.Domain
	}
	w.Header().Add("Access-Control-Allow-Origin", app.cnf.Srv.Domain)
	http.SetCookie(w, &cookies)
	return nil
}

func (app Application) readCookies(r *http.Request, u *UserProfile) error {
	cookiesValue, err := r.Cookie(string(app.contextKey))
	if err != nil {
		return err
	}
	b, err := base64.RawStdEncoding.DecodeString(cookiesValue.Value)
	if err != nil {
		return err
	}
	dec, err := app.sg.Decrypt(b)
	if err != nil {
		return err
	}
	err = json.Unmarshal(dec, u)
	return err
}

func (app Application) readContextValue(ctx context.Context) (user *UserProfile, err error) {
	var ok bool
	user, ok = ctx.Value(app.contextKey).(*UserProfile)
	if !ok {
		err = errors.New("invalide context value")
	}
	return
}

// https://dev.megaplan.ru/apps/common.html#application-page
func (app *Application) megaplanverify(h http.Handler) http.Handler {
	var (
		mpdomain = os.Getenv("MPDOMAIN")
		mpuuid   = os.Getenv("APPUUID")
	)
	var responseAuthError = func(w http.ResponseWriter, err error) {
		Jsonify(w, map[string]string{
			"megaplanDomain": mpdomain,
			"appUUID":        mpuuid,
			"error":          err.Error(),
		}, http.StatusUnauthorized)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверяем наличие наших куков по ключу, если есть, то передаем в контексте
		// если нет (будет ошибка), то идем дальше и проверяем наличие ключей для установки куков
		// fmt.Println(r.Header.Get("x-user-id"))
		var ctx = r.Context()
		if app.cnf.Debug {
			// в режиме дебага просто назначается дефолтный профиль
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.Header().Add("Access-Control-Expose-Headers", "*")
			var prof UserProfile
			if fakeSign := r.URL.Query().Get("userSign"); fakeSign != "" {
				fakeUserID, err := strconv.ParseUint(fakeSign, 10, 64)
				if err != nil {
					Jsonify(w, err, http.StatusInternalServerError)
					return
				}
				log.Println("set fake user with id:", fakeSign)
				app.db.GetFakeUser(ctx, fakeUserID, &prof)
			} else {
				if err := app.readCookies(r, &prof); err != nil {
					prof = DefaultProfile
				}
			}
			if err := app.setCookies(w, &prof); err != nil {
				log.Println("ERROR setCookies:", err)
				w.WriteHeader(500)
				return
			}
			h.ServeHTTP(w, r.WithContext(context.WithValue(ctx, app.contextKey, &prof)))
			return
		}
		var sessionID = r.URL.Query().Get("sessionId")
		var profile UserProfile
		if err := app.readCookies(r, &profile); err == nil {
			var valideSessionID bool
			if sessionID == "" {
				valideSessionID = true
			} else {
				valideSessionID = sessionID == profile.SessionID
			}
			if profile.UserID != 0 && valideSessionID {
				h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), app.contextKey, &profile)))
				return
			}
		}
		userSign := r.URL.Query().Get("userSign")
		if userSign == "" {
			ref, err := url.Parse(r.Referer())
			if err != nil {
				log.Println(err)
				responseAuthError(w, err)
				return
			}
			userSign = ref.Query().Get("userSign")
			if userSign == "" {
				responseAuthError(w, errors.New("key userSign not found"))
				return
			}
		}
		response, err := app.mpapi.CheckUser(userSign)
		if err != nil {
			responseAuthError(w, fmt.Errorf("check userSign ERROR: %s", err))
			return
		}
		defer response.Body.Close()
		if err := json.NewDecoder(response.Body).Decode(megaplan.ExpectedResponse(&profile)); err != nil {
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		if !profile.CanLogin {
			log.Println("ERROR: user can't login")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		profile.SessionID = sessionID
		if err := app.setCookies(w, &profile); err != nil {
			log.Println("ERROR setCookies:", err)
			w.WriteHeader(500)
			return
		}
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), app.contextKey, &profile)))
	})
}
