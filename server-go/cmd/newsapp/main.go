package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"newsapp/internal/config"
	"newsapp/internal/data"
	"newsapp/internal/handlers"
	"newsapp/internal/services"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := data.NewStore(ctx, cfg.MongoURI, cfg.MongoDB, cfg.MongoCollection)
	if err != nil {
		log.Fatal("mongo connection failed:", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = store.Disconnect(shutdownCtx)
	}()

	redisClient := services.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err := services.RedisPing(ctx, redisClient); err != nil {
		log.Println("redis ping failed:", err)
	}

	articlesHandler := &handlers.ArticlesHandler{
		Store:      store,
		Redis:      redisClient,
		APIKey:     cfg.APIKey,
		NewsAPIKey: cfg.NewsAPIKey,
	}

	mux := http.NewServeMux()
	mux.Handle("/articles/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			writeCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		category := strings.TrimPrefix(r.URL.Path, "/articles/")
		if category == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		writeCORSHeaders(w)
		articlesHandler.ServeHTTP(w, handlers.WithCategory(r, category))
	}))

	cron := services.StartCron(context.Background(), store, cfg.NewsAPIKey)
	defer cron.Stop()

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Println("server listening on", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("server shutdown error:", err)
	}
}

func writeCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Api-Key, Key")
	w.Header().Set("Access-Control-Max-Age", "300")
}
