package data

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ArticleStore interface {
	UpdateDB(ctx context.Context, category string, articles []GNewsArticle) error
	FetchDB(ctx context.Context, category string, skip, limit int64) ([]Article, error)
}

type Store struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewStore(ctx context.Context, mongoURI, dbName, collection string) (*Store, error) {
	if mongoURI == "" {
		return nil, errors.New("MONGO_ATLAS is required")
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, err
	}

	return &Store{
		client:     client,
		collection: client.Database(dbName).Collection(collection),
	}, nil
}

func (s *Store) Disconnect(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func (s *Store) UpdateDB(ctx context.Context, category string, articles []GNewsArticle) error {
	for _, article := range articles {
		if err := s.insertIfMissing(ctx, category, article); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) insertIfMissing(ctx context.Context, category string, article GNewsArticle) error {
	filter := bson.M{"title": article.Title}
	result := s.collection.FindOne(ctx, filter)
	if result.Err() == nil {
		return nil
	}
	if result.Err() != mongo.ErrNoDocuments {
		return result.Err()
	}

	payload := bson.M{
		"category":    category,
		"title":       article.Title,
		"description": article.Description,
		"content":     article.Content,
		"url":         article.URL,
		"image":       article.Image,
		"publishedAt": article.PublishedAt,
		"source":      article.Source,
	}

	_, err := s.collection.InsertOne(ctx, payload)
	return err
}

func (s *Store) FetchDB(ctx context.Context, category string, skip, limit int64) ([]Article, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"category": category},
			{"content": primitive.Regex{Pattern: category, Options: "i"}},
		},
	}
	opts := options.Find().SetSort(bson.D{{Key: "publishedAt", Value: -1}}).SetSkip(skip).SetLimit(limit)

	cursor, err := s.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []Article
	for cursor.Next(ctx) {
		var article Article
		if err := cursor.Decode(&article); err != nil {
			return nil, err
		}
		results = append(results, article)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func WithTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 10*time.Second)
}
