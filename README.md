# Tiny Link

A small Go URL-shortener learning project using the standard HTTP library and PostgreSQL through pgx. It separates HTTP handlers from a storage interface and includes an in-memory store for tests.

## Current status

**Known persistence issue:** the generator currently encodes six random bytes into an eight-character URL-safe code, while `migrations/001_create_urls.sql` defines `code VARCHAR(6)`. A database created from that migration cannot store newly generated codes. Align the generator and schema, including any existing database, before expecting URL creation to work with PostgreSQL.

The current handler/store tests use in-memory storage and do not exercise the PostgreSQL schema. A successful unit-test run therefore does not validate persistent URL creation.

## Implemented behavior

- `POST /api/urls` accepts one JSON object containing an absolute HTTP or HTTPS URL.
- Request parsing rejects unknown fields, invalid JSON and additional JSON values; request bodies are capped at 1 MiB.
- Short codes use `crypto/rand` and URL-safe Base64, with up to five insertion attempts for code conflicts.
- `GET /{code}` returns a 302 redirect for a known mapping, or 404 when absent.
- PostgreSQL storage uses a connection pool, parameterised queries and a primary key for codes.

## Local setup

Requirements: Go matching `go.mod` (currently `1.27.2`), Docker with Compose, and ports 5432 and 8080 available. Compose starts **only PostgreSQL**; run the API separately.

```sh
git clone https://github.com/prathibha97/tiny-link.git
cd tiny-link
docker compose up -d postgres
docker compose ps
```

Once PostgreSQL is healthy, initialise a fresh development database:

```sh
docker compose exec -T postgres psql -U app -d url_shortener < migrations/001_create_urls.sql
```

The migration is not automatically applied and is not idempotent. It currently contains the code-length issue described above. The credentials in Compose are local development defaults.

Run the API with a `DATABASE_URL` matching your local Compose configuration:

```sh
export DATABASE_URL='postgres://app:local_dev_password@localhost:5432/url_shortener?sslmode=disable'
go run ./cmd/api
```

The server listens on `:8080` and currently uses a fixed public base URL of `http://localhost:8080`.

## API examples

After resolving the persistence issue:

```sh
curl -i -X POST http://localhost:8080/api/urls \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://go.dev"}'
```

The intended successful response is HTTP 201 with `code`, `short_url` and `original_url`. Request the returned `short_url` to receive an HTTP 302 redirect.

## Build and tests

```sh
go build ./...
go test ./...
```

GitHub Actions runs build and tests for pushes and pull requests targeting `main`. Tests cover handler behavior and the in-memory store; PostgreSQL integration coverage is still needed. No local runtime or database verification was performed for this documentation update.

## Design and limitations

- The storage interface allows handler tests to run without a database; the executable wires in PostgreSQL.
- No authentication, rate limiting, abuse controls, UI or custom aliases are implemented.
- The schema contains an `expires_at` column, but expiration is not enforced by the handlers/storage queries.
- TLS, configurable public URLs, graceful shutdown and explicit HTTP server timeouts remain deployment work.
- This is a learning project with known limitations, rather than a production service.

## Layout

- `cmd/api/` — HTTP server and storage wiring.
- `internal/shortener/` — handlers, storage interface, implementations and tests.
- `migrations/` — database schema.
- `docker-compose.yml` — local PostgreSQL.
- `.github/workflows/go.yml` — build and unit-test workflow.
