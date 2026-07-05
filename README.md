# Qonto Bulk Transfers

Backend engineering skills test implementation in Go.

The service exposes a bulk transfer API for moving money out of one Qonto bank account. It validates the request, computes the total amount, checks that the origin account has enough funds, debits the account, and records every outgoing transfer atomically. A bulk request is all-or-nothing: either every transfer is stored and the account is debited once, or nothing changes.

Money is stored and processed as integer cents (`BIGINT` in PostgreSQL and `int64` in Go). Amount strings from JSON are parsed into cents before any business logic runs; floats are never used for money.

## Prerequisites

- Go 1.26.4 or compatible.
- Docker with Docker Compose.

## Docker Compose

The fastest full-stack startup path is:

```sh
docker compose up --build
```

This builds and starts the API plus PostgreSQL. The API is available at `http://localhost:8080`, and PostgreSQL runs in Docker. On a fresh Docker volume, migrations and seed data are initialized automatically from `migrations/`.

To reset the Docker environment and recreate the database from scratch:

```sh
docker compose down -v
docker compose up --build
```

## Run PostgreSQL

For local Go development, start only the PostgreSQL 16 container:

```sh
docker compose up -d postgres
```

The default local database URL is:

```sh
postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable
```

## Reset The Database

Reset the database from scratch and apply all migrations:

```sh
./scripts/reset-db.sh
```

The reset script starts PostgreSQL if needed, drops and recreates the `public` schema, applies every SQL file in `migrations/`, and seeds one account:

- Organization: `ACME Corp`
- IBAN: `FR10474608000002006107XXXXX`
- BIC: `OIVUSCLQXXX`
- Balance: `10000000` cents, equal to `100000.00` EUR

To inspect the database manually:

```sh
./scripts/psql.sh
```

## Run Tests

With PostgreSQL running and migrated:

```sh
go test ./... -count=1
```

The PostgreSQL store tests use `DATABASE_URL` when set, otherwise they use the default local URL above. If PostgreSQL is not reachable, those integration tests skip themselves; for submission review, run them against the local database.

## Start The API Server

Start the API server:

```sh
go run ./cmd/api
```

By default the server listens on `:8080`. You can override runtime settings with:

```sh
DATABASE_URL='postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable' HTTP_ADDR=':8080' go run ./cmd/api
```

## Endpoint

`POST /transfers/bulk`

Required header:

```http
Content-Type: application/json
```

Optional header:

```http
Idempotency-Key: <client-generated-key>
```

The request body shape is:

```json
{
  "organization_bic": "OIVUSCLQXXX",
  "organization_iban": "FR10474608000002006107XXXXX",
  "credit_transfers": [
    {
      "amount": "14.5",
      "currency": "EUR",
      "counterparty_name": "Bip Bip",
      "counterparty_bic": "CRLYFRPPTOU",
      "counterparty_iban": "EE383680981021245685",
      "description": "Wonderland/4410"
    }
  ]
}
```

Amounts are decimal strings in EUR. They are accepted only when they can be represented exactly as positive integer cents.

## Example Requests

Reset the database before trying the examples if you want deterministic balances:

```sh
./scripts/reset-db.sh
go run ./cmd/api
```

In another terminal, send `sample1`, which succeeds from the seeded account:

```sh
curl -i \
  -X POST 'http://localhost:8080/transfers/bulk' \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: sample1-success' \
  --data-binary '@assets/sample1.json'
```

Expected result: `204 No Content`.

Replay the same request with the same idempotency key:

```sh
curl -i \
  -X POST 'http://localhost:8080/transfers/bulk' \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: sample1-success' \
  --data-binary '@assets/sample1.json'
```

Expected result: `204 No Content` again, without a second debit or duplicate transfer rows.

Send `sample2`, which is larger than the seeded account balance:

```sh
curl -i \
  -X POST 'http://localhost:8080/transfers/bulk' \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: sample2-insufficient' \
  --data-binary '@assets/sample2.json'
```

Expected result: `422 Unprocessable Entity` with:

```json
{"error":"insufficient_funds"}
```

## Status Codes

- `204 No Content`: bulk transfer accepted, debited, and recorded. Also returned for an idempotent replay of the same successful request.
- `400 Bad Request`: invalid JSON, malformed request body, unknown fields, empty body, oversized body, or validation failure.
- `404 Not Found`: origin account was not found for the supplied organization IBAN and BIC.
- `409 Conflict`: the same organization IBAN, BIC, and `Idempotency-Key` were previously used with a different normalized payload.
- `415 Unsupported Media Type`: `Content-Type` is not `application/json`.
- `422 Unprocessable Entity`: origin account exists but has insufficient funds for the whole bulk request.
- `500 Internal Server Error`: unexpected server or database error.

## Assignment Feedback

- Time spent: More than 6 hours.
- Pride in the work: Very proud.

The extra time went into financial correctness, concurrency, idempotency, failure-mode handling, integration tests, and reproducible Docker execution.
