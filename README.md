# Transactional Bulk Transfer Service

[![CI](https://github.com/azamir911/transactional-bulk-transfer-service/actions/workflows/ci.yml/badge.svg)](https://github.com/azamir911/transactional-bulk-transfer-service/actions/workflows/ci.yml)

A production-oriented Go service for processing bulk bank transfers with PostgreSQL-backed atomicity, idempotency, and concurrency safety.

Each request is all-or-nothing: the origin account is debited once and every outgoing transfer is recorded in the same database transaction, or no state changes are committed.

## Highlights

* Atomic bulk processing within one PostgreSQL transaction
* Conditional account debit that prevents concurrent overdrafts
* Scoped idempotency keys with canonical payload hashing
* Safe replay of successful and stable failed outcomes
* Exact money handling using integer cents only
* Strict JSON decoding and structured validation errors
* Integration tests for concurrency, replay, conflict, and rollback behavior
* Reproducible Docker Compose development environment

## Architecture

```mermaid
flowchart LR
    Client --> HTTP[HTTP API]
    HTTP --> Domain[Transfer validation and normalization]
    Domain --> Store[PostgreSQL store]
    Store --> Account[Bank account]
    Store --> Transfers[Transfer rows]
    Store --> Idempotency[Idempotency records]
```

| Package | Responsibility |
| --- | --- |
| `internal/money` | Parse decimal EUR strings into integer cents with overflow checks |
| `internal/transfer` | Request validation, command normalization, canonical hashing, and domain errors |
| `internal/store/postgres` | Transactions, atomic debit, transfer persistence, and idempotency |
| `internal/httpapi` | Strict HTTP decoding and error-to-status mapping |
| `internal/config` | Runtime configuration and local defaults |
| `cmd/api` | Dependency wiring, PostgreSQL pool, HTTP server, and graceful shutdown |

## Transaction Flow

A request is processed as one commit boundary:

1. Validate and normalize the complete bulk request.
2. Create or lock the scoped idempotency record when a key is supplied.
3. Debit the account using an atomic conditional `UPDATE`.
4. Insert every transfer with the same `bulk_request_id`.
5. Persist the idempotency result.
6. Commit the transaction.

Any unexpected failure before commit rolls back the debit, transfer rows, and idempotency state together.

## Concurrency Safety

The balance check and debit happen in one SQL statement:

```sql
UPDATE bank_accounts
SET balance_cents = balance_cents - $1,
    updated_at = now()
WHERE iban = $2
  AND bic = $3
  AND balance_cents >= $1
RETURNING id;
```

Concurrent requests cannot both spend the same balance. PostgreSQL serializes conflicting updates, and the balance predicate is evaluated as part of the write.

Retries using the same scoped idempotency key serialize through a row locked with `FOR UPDATE`. The first committed result is replayed without a second debit. Reusing the same key with a different normalized payload returns a conflict.

## Money Representation

Money is never represented with floating-point values.

* API amounts are decimal strings such as `"14.50"`.
* Business logic uses `int64` cents.
* PostgreSQL stores balances and transfer amounts as `BIGINT`.
* Outgoing transfer rows use negative cents, enforced by a database constraint.

## Run With Docker

```bash
docker compose up --build
```

The API listens on `http://localhost:8080`. PostgreSQL migrations and seed data are initialized automatically for a fresh volume.

Reset the environment:

```bash
docker compose down -v
docker compose up --build
```

## Local Development

Start only PostgreSQL:

```bash
docker compose up -d postgres
./scripts/reset-db.sh
```

Run the API:

```bash
go run ./cmd/api
```

Default configuration:

```text
DATABASE_URL=postgres://bulk:bulk@localhost:5432/bulk_transfers?sslmode=disable
HTTP_ADDR=:8080
```

## API

### `POST /transfers/bulk`

```json
{
  "organization_bic": "OIVUSCLQXXX",
  "organization_iban": "FR10474608000002006107XXXXX",
  "credit_transfers": [
    {
      "amount": "14.50",
      "currency": "EUR",
      "counterparty_name": "Bip Bip",
      "counterparty_bic": "CRLYFRPPTOU",
      "counterparty_iban": "EE383680981021245685",
      "description": "Invoice 4410"
    }
  ]
}
```

Optional header:

```http
Idempotency-Key: <client-generated-key>
```

### Responses

| Status | Meaning |
| --- | --- |
| `204 No Content` | Bulk transfer committed, or a successful idempotent replay |
| `400 Bad Request` | Invalid JSON or request validation failure |
| `404 Not Found` | Origin account does not exist |
| `409 Conflict` | Idempotency key reused with a different normalized payload |
| `415 Unsupported Media Type` | Content type is not JSON |
| `422 Unprocessable Entity` | Insufficient funds for the complete bulk request |
| `500 Internal Server Error` | Unexpected server or database failure |

## Validation

```bash
make check
```

The validation target starts PostgreSQL, resets the schema, verifies formatting, runs `go vet`, executes the full test suite, and runs the race detector.

The tests cover:

* Exact decimal-to-cents parsing and overflow
* Strict request validation and HTTP error mapping
* Atomic success and rollback behavior
* Insufficient funds and missing accounts
* Idempotent replay and payload conflicts
* Concurrent retries with the same key
* Concurrent requests with different keys that cannot overdraw an account

## Tradeoffs

The service intentionally keeps debit, transfer insertion, and idempotency state in one transaction because the API contract requires all-or-nothing behavior.

A larger payment platform would typically separate durable acceptance or fund reservation from asynchronous execution. That design would add an outbox, bulk and per-transfer state machines, retries, reconciliation jobs, and operational tooling for ambiguous or stuck payments.
