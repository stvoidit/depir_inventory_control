package server

import (
	"context"
	"log"
	"time"
)

func (app *Application) reloadCache() {
	start := time.Now()
	ctx, cancel := context.WithDeadline(context.Background(), start.Add(time.Minute*5))
	defer cancel()
	if err := app.db.GetAllImages(ctx, app.cache); err != nil {
		log.Println("ERROR reloadCache.GetAllImages:", err)
		return
	}
	log.Println("cache reload", time.Since(start))
}
