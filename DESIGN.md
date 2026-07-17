# Design Notes

This document explains the main technical decisions, correctness guarantees, tradeoffs, and production considerations for the transactional bulk transfer service.

## Package Structure

* `internal/money` parses EUR amount strings into integer cents and sums cents with overflow checks. It intentionally avoids floating-point arithmetic.
* `internal/transfer` owns the API request shape, validation, command normalization, canonical hashing, and domain errors such as insufficient funds or idempotency conflict.
* `internal/store/postgres` persists validated commands. It owns transactions, atomic debit, transfer insertion, and idempotency records.
* `internal/httpapi` exposes `POST /transfers/bulk`, performs strict JSON decoding, maps domain errors to HTTP responses, and keeps transport concerns out of persistence.
* `internal/config` loads runtime configuration from environment variables with local-development defaults.
* `cmd/api` wires configuration, PostgreSQL pooling, the HTTP handler, and graceful server shutdown.

## Transaction Boundary

Each bulk request is processed inside one PostgreSQL transaction because the public contract is all-or-nothing: the origin account is debited only when every outgoing transfer can be recorded.

The transaction performs these operations as one unit:

1. Optionally create or lock the idempotency record.
2. Debit the origin account with an atomic conditional update.
3. Insert every outgoing transfer with the same `bulk_request_id`.
4. Persist the final idempotency outcome when a key was supplied.
5. Commit.

Any unexpected failure before commit rolls the transaction back and leaves the database unchanged.

## Atomic Debit

The balance check and debit use one conditional statement:

```sql
UPDATE bank_accounts
SET balance_cents = balance_cents - $1,
    updated_at = now()
WHERE iban = $2
  AND bic = $3
  AND balance_cents >= $1
RETURNING id;
```

This prevents a time-of-check/time-of-use race. PostgreSQL serializes conflicting row updates, and the balance predicate is evaluated as part of the write. Concurrent requests cannot both spend the same cents.

When no row is returned, the store distinguishes a missing account from an existing account with insufficient funds. Those outcomes map to `404` and `422` respectively.

## Money and Ledger Convention

Balances and transfer amounts are stored as integer cents.

Outgoing transfers are inserted into `transactions.amount_cents` as negative values because they represent money leaving the account. The schema enforces `CHECK (amount_cents < 0)`.

* Account balance debit: subtract the positive bulk total from `bank_accounts.balance_cents`.
* Transfer row: persist each outgoing transfer as `-amount_cents`.

## Idempotency

Idempotency is optional and controlled by the `Idempotency-Key` header. A key is scoped by:

* `organization_iban`
* `organization_bic`
* `idempotency_key`

The database enforces that scope with a unique constraint. The request is represented by a canonical hash of the normalized command rather than raw JSON bytes. Insignificant whitespace is removed during normalization, and equivalent values such as `1.2` and `1.20` produce the same cents value and hash.

Behavior:

* Same scoped key and same normalized payload returns a replay.
* Same scoped key and different normalized payload returns `409 idempotency_conflict`.
* Successful outcomes persist status `succeeded` and the `bulk_request_id`.
* Stable business failures persist status `failed`; current examples are `404 account_not_found` and `422 insufficient_funds`.
* Requests without a key are processed independently and create no idempotency record.

Persisting stable business failures makes retries deterministic. A retry after an insufficient-funds response returns the same recorded outcome instead of changing because of later balance activity.

## Concurrency

Concurrent retries with the same scoped key serialize through the idempotency record. The first request inserts a `processing` row. A concurrent request locks the same row with `FOR UPDATE`, waits for the first transaction to finish, and then replays the committed result or detects a payload conflict.

Requests with different keys but the same account are protected by the conditional debit. Multiple callers may race, but only requests whose balance update succeeds can commit. Losing requests insert no transfer rows.

## Failure Modes

* Crash before commit: no debit, transfers, or idempotency state is durable.
* Crash after commit but before the HTTP response: the transaction is durable and a retry replays the stored result.
* Concurrent same-key retries: callers serialize on the idempotency record.
* Insufficient funds: no debit or transfer rows are created; keyed requests persist the stable `422` outcome.
* Payload conflict: the existing idempotency record remains unchanged and the request returns `409`.

## Tradeoffs and Evolution

A single transaction is the clearest implementation while the API requires atomic processing of the complete batch and all work remains inside one database.

A larger payment platform would likely separate durable acceptance or fund reservation from asynchronous execution. That design would introduce an outbox, explicit bulk and per-transfer state machines, independent retries, reconciliation jobs, and operational tooling for ambiguous or stuck payments.

Processing each transfer independently without a prior reservation or durable bulk state would violate all-or-nothing semantics. Earlier transfers could succeed before a later transfer fails, leaving a partial batch with no reliable compensation boundary.
