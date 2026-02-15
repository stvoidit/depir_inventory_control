package server

import (
	"context"
	"errors"
	"inventory_control/api"
	"inventory_control/config"
	"inventory_control/store"
	"inventory_control/utils"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/stvoidit/gosmtp"
	"github.com/stvoidit/megaplan"
)

// Application - сборник всего необходимого в одну структуру
type Application struct {
	srv        *http.Server         // http.Server
	db         *store.DB            // подключение к БД
	v3api      *api.ClientV3        // мегаплан API v3
	mpapi      *megaplan.API        // мегаплан API v1
	sender     *gosmtp.Sender       // отправлялка почт
	sg         *utils.Cryptographer // шифрование
	tgbot      *tgbotapi.BotAPI     // телеграм бот
	scheduler  *utils.JobsScheduler // планировщик задач
	contextKey contextKey           // ключ контекста для context.Values
	httpClient *http.Client         // http.Client
	cnf        *config.Config       // конфиг
	cache      *sync.Map            // каш фотографий
	ssep       *PoolSSE             // пул клиентов SSE
}

// NewApplication - фабрика
func NewApplication(cnf *config.Config) *Application {
	db, err := store.NewDB(
		cnf.DB.Host,
		cnf.DB.Port,
		cnf.DB.Login,
		cnf.DB.Password,
		"megaplan",
		cnf.DB.Departments)
	if err != nil {
		panic(err)
	}
	sender := gosmtp.NewSender(cnf.SMTP.Login, cnf.SMTP.Password, cnf.SMTP.Login, cnf.SMTP.Server)
	v3api := api.NewClient(cnf.Megaplan.Domain, cnf.Megaplan.Token, cnf.Megaplan.InsecureSkipVerify)
	v3api.EnableCompression(true)
	mpapi := megaplan.NewAPI(cnf.Megaplan.UUID, cnf.Megaplan.Token, cnf.Megaplan.Domain)
	mpapi.EnableCompression(true)
	var bot *tgbotapi.BotAPI
	if cnf.TGBOT.TokenAPI != "" {
		bot, err = tgbotapi.NewBotAPI(cnf.TGBOT.TokenAPI)
		if err != nil {
			panic(err)
		}
	}
	return &Application{
		sg:         utils.NewCryptographer(cnf.Srv.Secret),
		db:         db,
		v3api:      v3api,
		mpapi:      mpapi,
		sender:     sender,
		tgbot:      bot,
		contextKey: "profile",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		cache:      new(sync.Map),
		ssep:       NewPoolSSE(),
		cnf:        cnf}
}

// ListenAndServe - http.ListenAndServe + graceful shutdown
func (app *Application) ListenAndServe() (err error) {
	r := mux.NewRouter()
	app.setHandlers(r)
	app.initTGbot(r)
	app.setStatic(r)
	app.srv = &http.Server{
		Addr:         app.cnf.Srv.Address,
		Handler:      handlers.LoggingHandler(os.Stdout, r),
		ErrorLog:     log.Default(),
		ReadTimeout:  time.Second * 30,
		WriteTimeout: time.Second * 30,
	}
	ctxShutdown := app.shutdown()
	app.scheduler = utils.NewJobsScheduler(ctxShutdown)
	app.srv.RegisterOnShutdown(app.db.Close)
	app.srv.RegisterOnShutdown(app.v3api.Close)
	app.srv.RegisterOnShutdown(app.scheduler.Close)
	go func() {
		go app.reloadCache()
		if keyFile, certFile := os.Getenv("KEY_FILE"), os.Getenv("CERT_FILE"); keyFile != "" && certFile != "" {
			log.Printf("https://%s\n", app.srv.Addr)
			err = app.srv.ListenAndServeTLS(certFile, keyFile)
		} else {
			log.Printf("http://%s\n", app.srv.Addr)
			err = app.srv.ListenAndServe()
		}
		if err != nil {
			log.Fatalln(err)
		}
	}()
	go func() {
		if app.tgbot != nil && !app.cnf.Debug {
			time.Sleep(time.Second)
			var whendpoint = (url.URL{
				Scheme: "https",
				Host:   app.cnf.Srv.Domain,
				Path:   "/tgbot/hook",
			})
			wh, err := tgbotapi.NewWebhook(whendpoint.String())
			if err != nil {
				log.Fatal(err)
			}
			resp, err := app.tgbot.Request(wh)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("%+v\n", resp)
			info, err := app.tgbot.GetWebhookInfo()
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("%+v\n", info)
		}
	}()
	if !app.cnf.Debug {
		app.loadJobs()
	}
	<-ctxShutdown.Done()
	return
}

func (app *Application) setHandlers(r *mux.Router) {
	r.PathPrefix("/files/").Subrouter().HandleFunc("/image/{fileUUID}.jpeg", app.GetImageFile).Methods(http.MethodGet)
	sr := r.PathPrefix("/api/").Subrouter()
	sr.Use(handlers.CompressHandler, app.megaplanverify)
	sr.HandleFunc("/init", app.InitHandler)
	sr.HandleFunc("/items_requests", app.ItemsRequests).Methods(http.MethodGet)
	sr.HandleFunc("/warehouse_items", app.WarehouseItems).Methods(http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete)
	sr.HandleFunc("/warehouse_items.xlsx", app.WarehouseItemsDownload).Methods(http.MethodGet)
	sr.HandleFunc("/warehouse_items/image", app.HandlerWarehouseItemImage).Methods(http.MethodPost, http.MethodDelete)
	sr.HandleFunc("/journal_warehouse/{id}", app.HandlerJournalWarehouse).Methods(http.MethodGet)
	sr.HandleFunc("/create_request", app.CreateRequest)
	sr.HandleFunc("/request/{id}", app.Request).Methods(http.MethodGet, http.MethodPut, http.MethodDelete)
	sr.HandleFunc("/request/{id}/status", app.ChangeStatus).Methods(http.MethodPost)
	sr.HandleFunc("/roles_settings", app.RolesSettings).Methods(http.MethodGet, http.MethodPost)
	sr.HandleFunc("/executors", app.AvailableExecutors).Methods(http.MethodGet, http.MethodPost)
	sr.HandleFunc("/request/pdf/{id}", app.HandlerPDF).Methods(http.MethodGet)
	sr.HandleFunc("/events", ClientConnectionHandler(app.ssep))
	sr.HandleFunc("/search_user", app.HandleSearchUser)
}

func (app *Application) initTGbot(r *mux.Router) {
	if app.tgbot == nil {
		return
	}
	br := r.PathPrefix("/tgbot/").Subrouter()
	br.HandleFunc("/hook", app.TelegramBotWebHook).Methods(http.MethodPost, http.MethodGet)
}

func (app *Application) setStatic(router *mux.Router) {
	router.PathPrefix("/").Handler(http.FileServer(http.FS(FileSystemSPA("/www/data/static"))))
}

func (app *Application) shutdown() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	var sigChan = make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		close(sigChan)
		time.AfterFunc(time.Second, cancel)
		if err := app.srv.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, context.DeadlineExceeded) {
			log.Println("shutdown error:", err)
			return
		}
		log.Println("server shutdown")
	}()
	return ctx
}
