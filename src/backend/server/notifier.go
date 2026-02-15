package server

import (
	"context"
	"fmt"
	"inventory_control/store"
	"inventory_control/utils"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stvoidit/gosmtp"
)

// NotifyAboutRequest - ...
func (app Application) NotifyAboutRequest(requestID uint64) {
	var ctx = context.Background()
	nis, err := app.db.GetNotifiedInfo(ctx, requestID)
	if err != nil {
		log.Println("ERROR GetNotifiedInfo:", err)
		return
	}
	chatsID, err := app.db.SelectChatsTG(ctx)
	if err != nil {
		log.Println("ERROR SelectChatsTG:", err)
		return
	}
	for i := range nis {
		if err := app.notify(nis[i], chatsID); err != nil {
			log.Println("ERROR notify:", err)
			continue
		} else {
			if err := app.db.ChangeStatusNotified(ctx, requestID, nis[i].StatusID); err != nil {
				log.Println("ERROR ChangeStatusNotified:", err)
			}
			log.Println("NOTIFICATION SENT:", requestID, nis[i].StatusLabel)
		}
	}
}

// NotifyAboutReturnInWork - оповещение о возврате в работу из статуса "выдано"
func (app Application) NotifyAboutReturnInWork(ir store.ItemsRequest, userID uint64) {
	var ctx = context.Background()
	if app.db.CheckingReturningAfterIssued(ctx, ir, userID) {
		chatsID, err := app.db.SelectChatsTG(ctx)
		if err != nil {
			log.Println("ERROR SelectChatsTG:", err)
			return
		}
		var tgmsg = fmt.Sprintf("%s вернул заявку на доработку, указав причину: %s\n\n<a href=\"https://%s/requests#%d\">Заявка №%d</a>",
			ir.Customer.FIO,
			ir.ReturnComment,
			app.cnf.Srv.Domain,
			ir.ID,
			ir.ID)
		for i := range chatsID {
			app.sendBotMessage(chatsID[i], tgmsg)
		}
	}
}

func (app Application) notify(ni store.NotifiedInfo, chatsID []int64) (err error) {
	if ni.StatusID == 6 || ni.StatusID == 5 || ni.StatusID == 4 {
		err = app.sender.SendMessage(gosmtp.NewMessage().
			SetTO(ni.RecipientEmail).
			SetBCC(app.cnf.SMTP.Developers...).
			SetSubject("Заявка на канцелярскую продукцию").
			SetText(ni.TextBody(app.cnf.Srv.Domain)))
	}
	if ni.StatusID == 2 {
		if len(chatsID) > 0 && app.tgbot != nil {
			var tgmsg = fmt.Sprintf("Поступила новая заявка на канцелярскую продукцию\nЗаказчик: %s\n\n<a href=\"https://%s/requests#%d\">Заявка №%d</a>",
				ni.Customer,
				app.cnf.Srv.Domain,
				ni.RequestID,
				ni.RequestID)
			for i := range chatsID {
				app.sendBotMessage(chatsID[i], tgmsg)
			}
		}
	}
	return
}

func (app Application) sendBotMessage(chaID int64, text string) {
	if app.tgbot == nil {
		log.Print("ERROR app.tgbot is nil pointer")
		return
	}
	if _, err := app.tgbot.Send(tgbotapi.MessageConfig{
		BaseChat:              tgbotapi.BaseChat{ChatID: chaID, ReplyToMessageID: 0},
		Text:                  text,
		DisableWebPagePreview: true,
		ParseMode:             tgbotapi.ModeHTML,
	}); err != nil {
		fmt.Println(err)
	}
}

func (app Application) loadJobs() {
	var ctx = context.Background()
	var jobFunc = func() {
		requestsID, err := app.db.ActualizePostponedUntilToday(ctx)
		if err != nil {
			log.Println("ERROR ActualizePostponedUntilToday:", err)
			return
		}
		if len(requestsID) == 0 {
			return
		}
		chatsID, err := app.db.SelectChatsTG(ctx)
		if err != nil {
			log.Println("ERROR SelectChatsTG:", err)
			return
		}
		for i := range requestsID {
			var tgmsg = fmt.Sprintf("Вам необходимо продолжить обработку отложенной заявки на канцелярскую продукцию \n\n<a href=\"https://%s/requests#%d\">Заявка №%d</a>",
				app.cnf.Srv.Domain,
				requestsID[i],
				requestsID[i])
			for i := range chatsID {
				app.sendBotMessage(chatsID[i], tgmsg)
				log.Println("INFO ActualizePostponedUntilToday:", requestsID[i])
			}
		}
	}
	jobFunc()
	app.scheduler.AddJob(1, utils.NewJob(9, 0, jobFunc))
}
