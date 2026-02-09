# Go backend (newsapp)

This Go service mirrors the current Node API behavior and is intended as the replacement backend.

## Setup

```bash
cd server-go
cp .env.example .env
```

Populate the environment variables:

- `API_KEY` — matches the header sent by the client.
- `NEWS_API_KEY` — GNews API token.
- `MONGO_ATLAS` — Mongo connection string.
- `MONGO_DB` — database name (defaults to `newsapp`).
- `MONGO_COLLECTION` — collection name (defaults to `articles`).
- `REDIS_ADDR` — Redis address (defaults to `localhost:6379`).
- `REDIS_PASSWORD` — Redis password if needed.
- `REDIS_DB` — Redis DB number (defaults to 0).
- `PORT` — HTTP port (defaults to 4000).

## Run

```bash
go run ./cmd/newsapp
```

## Endpoint

`POST /articles/{category}` with JSON body:

```json
{
  "limit": 20,
  "skip": 0
}
```

The response matches the MongoDB article schema used by the original Node service.
