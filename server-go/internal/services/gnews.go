package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"newsapp/internal/data"
)

const gnewsBaseURL = "https://gnews.io/api/v4"

func GetTopNewsArticles(client *http.Client, apiKey string) ([]data.GNewsArticle, error) {
	endpoint := fmt.Sprintf("%s/top-headlines?country=us&token=%s", gnewsBaseURL, apiKey)
	return fetchArticles(client, endpoint)
}

func GetArticlesByCategory(client *http.Client, apiKey, category string) ([]data.GNewsArticle, error) {
	endpoint := fmt.Sprintf("%s/search?q=%s&country=us&token=%s", gnewsBaseURL, category, apiKey)
	return fetchArticles(client, endpoint)
}

func fetchArticles(client *http.Client, url string) ([]data.GNewsArticle, error) {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var payload data.GNewsResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	return payload.Articles, nil
}
