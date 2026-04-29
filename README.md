# Go URL Shortener

A production-style URL shortener built in Go with PostgreSQL and Redis.

## 🚀 Features

* Shorten long URLs
* Redirect using short codes
* PostgreSQL for persistent storage
* Redis caching for fast lookups
* Clean layered architecture (handler → service → utils)

## 🧠 Architecture Highlights

* Service layer abstraction
* Cache-first strategy (Redis → DB fallback)
* Separation of concerns
* Scalable structure

## 🛠 Tech Stack

* Go (net/http)
* PostgreSQL
* Redis

## 📦 API

### Create Short URL

POST /shorten

```json
{ "url": "https://example.com" }
```

### Redirect

GET /{code}

## ⚙️ Setup

```bash
go mod tidy
go run .
```

## 🧪 Example

```bash
curl -X POST http://localhost:8080/shorten \
-H "Content-Type: application/json" \
-d '{"url": "https://google.com"}'
```

## 💡 Why this project?

Built to demonstrate backend system design including caching, database integration, and clean architecture in Go.
