# Chapterly

A learning project: a platform for publishing and reading books online, chapter by chapter. Inspired by Author.Today; not affiliated with it and uses none of its code, design or content.

**Stack:** Go API, PostgreSQL, Next.js (planned).

## Run the backend

```bash
cd backend-go
cp .env.example .env
go run ./cmd/migrate up
go run ./cmd/api
curl http://localhost:8080/health
```

Requires Go 1.27+ and a local PostgreSQL with a `library` database.

## Tests

```bash
cd backend-go
go test ./...
```

Database tests run when `TEST_DATABASE_URL` is set.
