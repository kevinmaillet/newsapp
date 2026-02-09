package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"newsapp/internal/data"
	"newsapp/internal/services"

	"github.com/redis/go-redis/v9"
)

type contextKey string

const categoryKey contextKey = "category"

type ArticlesHandler struct {
	Store      data.ArticleStore
	Redis      *redis.Client
	HTTPClient *http.Client
	APIKey     string
	NewsAPIKey string
}

type articleRequest struct {
	Limit int `json:"limit"`
	Skip  int `json:"skip"`
}

func (h *ArticlesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	category, ok := r.Context().Value(categoryKey).(string)
	if !ok || category == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing category"})
		return
	}
	if !h.authorized(r) {
		respondJSON(w, http.StatusUnauthorized, map[string]string{"error": "Wrong Api Key"})
		return
	}

	var payload articleRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil && err.Error() != "EOF" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	limit := payload.Limit
	if limit <= 0 {
		limit = 20
	}

	skip := payload.Skip
	cacheKey := category

	ctx, cancel := data.WithTimeout(r.Context())
	defer cancel()

	if skip == 0 {
		if cached, err := h.Redis.Get(ctx, cacheKey).Result(); err == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(cached))
			return
		}

		if h.NewsAPIKey != "" {
			articles, err := h.fetchNews(ctx, category)
			if err == nil {
				_ = h.Store.UpdateDB(ctx, category, articles)
			}
		}

		records, err := h.Store.FetchDB(ctx, category, int64(skip), int64(limit))
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch articles"})
			return
		}

		payloadBytes, err := json.Marshal(records)
		if err == nil {
			expiration := 2 * time.Hour
			if category == "topHeadlines" {
				expiration = time.Hour
			}
			_ = h.Redis.Set(ctx, cacheKey, payloadBytes, expiration).Err()
		}

		respondJSON(w, http.StatusOK, records)
		return
	}

	records, err := h.Store.FetchDB(ctx, category, int64(skip), int64(limit))
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch articles"})
		return
	}

	respondJSON(w, http.StatusOK, records)
}

func (h *ArticlesHandler) fetchNews(ctx context.Context, category string) ([]data.GNewsArticle, error) {
	if h.HTTPClient == nil {
		h.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}

	if category == "topHeadlines" {
		return services.GetTopNewsArticles(h.HTTPClient, h.NewsAPIKey)
	}
	return services.GetArticlesByCategory(h.HTTPClient, h.NewsAPIKey, category)
}

func (h *ArticlesHandler) authorized(r *http.Request) bool {
	if h.APIKey == "" {
		return true
	}

	key := r.Header.Get("Key")
	if key == "" {
		key = r.Header.Get("key")
	}
	if key == "" {
		key = r.Header.Get("X-Api-Key")
	}
	return key == h.APIKey
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WithCategory(r *http.Request, category string) *http.Request {
	ctx := context.WithValue(r.Context(), categoryKey, category)
	return r.WithContext(ctx)
}
