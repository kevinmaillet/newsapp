package services

import (
	"context"
	"log"
	"net/http"
	"time"

	"newsapp/internal/data"

	"github.com/robfig/cron/v3"
)

var categories = []string{
	"business",
	"technology",
	"health",
	"science",
	"entertainment",
	"politics",
}

func StartCron(ctx context.Context, store data.ArticleStore, apiKey string) *cron.Cron {
	scheduler := cron.New()
	client := &http.Client{Timeout: 10 * time.Second}

	_, _ = scheduler.AddFunc("0 9 * * *", func() {
		if apiKey == "" {
			log.Println("NEWS_API_KEY is missing; skipping cron fetch")
			return
		}

		cronCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		if articles, err := GetTopNewsArticles(client, apiKey); err == nil {
			if err := store.UpdateDB(cronCtx, "topHeadlines", articles); err != nil {
				log.Println("cron update top headlines:", err)
			}
		} else {
			log.Println("cron fetch top headlines:", err)
		}

		for _, category := range categories {
			if articles, err := GetArticlesByCategory(client, apiKey, category); err == nil {
				if err := store.UpdateDB(cronCtx, category, articles); err != nil {
					log.Println("cron update category:", err)
				}
			} else {
				log.Println("cron fetch category:", err)
			}
		}

		log.Println("cron job ran", time.Now().Format(time.RFC3339))
	})

	scheduler.Start()
	return scheduler
}
