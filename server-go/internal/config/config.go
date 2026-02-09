package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	APIKey          string
	NewsAPIKey      string
	MongoURI        string
	MongoDB         string
	MongoCollection string
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	Port            string
}

func Load() Config {
	_ = godotenv.Load()

	redisDB := 0
	if raw := os.Getenv("REDIS_DB"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			redisDB = parsed
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	mongoDB := os.Getenv("MONGO_DB")
	if mongoDB == "" {
		mongoDB = "newsapp"
	}

	collection := os.Getenv("MONGO_COLLECTION")
	if collection == "" {
		collection = "articles"
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	return Config{
		APIKey:          os.Getenv("API_KEY"),
		NewsAPIKey:      os.Getenv("NEWS_API_KEY"),
		MongoURI:        os.Getenv("MONGO_ATLAS"),
		MongoDB:         mongoDB,
		MongoCollection: collection,
		RedisAddr:       redisAddr,
		RedisPassword:   os.Getenv("REDIS_PASSWORD"),
		RedisDB:         redisDB,
		Port:            port,
	}
}
