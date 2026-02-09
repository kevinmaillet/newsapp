package data

import "time"

type Source struct {
	Name string `bson:"name" json:"name"`
	URL  string `bson:"url" json:"url"`
}

type Article struct {
	ID          string    `bson:"_id,omitempty" json:"id,omitempty"`
	Category    string    `bson:"category" json:"category"`
	Title       string    `bson:"title" json:"title"`
	Description string    `bson:"description" json:"description"`
	Content     string    `bson:"content" json:"content"`
	URL         string    `bson:"url" json:"url"`
	Image       string    `bson:"image" json:"image"`
	PublishedAt time.Time `bson:"publishedAt" json:"publishedAt"`
	Source      Source    `bson:"source" json:"source"`
}

// gnews response mapping

type GNewsResponse struct {
	Articles []GNewsArticle `json:"articles"`
}

type GNewsArticle struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	URL         string    `json:"url"`
	Image       string    `json:"image"`
	PublishedAt time.Time `json:"publishedAt"`
	Source      Source    `json:"source"`
}
