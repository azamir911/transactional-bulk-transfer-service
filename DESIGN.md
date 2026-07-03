# Design Notes

This document explains the main technical decisions, tradeoffs, and production considerations for the Qonto bulk transfers service.

## Package Structure

- `internal/money`: parses EUR amount strings into integer cents and sums cents with overflow checks. This package is intentionally small and does not use floating-point arithmetic.
- `internal/transfer`: owns the API request shape, validation, normalization into a command, canonical command hashing, and domain errors such as insufficient funds or idempotency conflict.
- `internal/store/postgres`: persists a validated bulk command in PostgreSQL. It owns transactions, atomic debit, transfer insertion, and idempotency rows.
- `internal/httpapi`: exposes the HTTP handler for `POST /transfers/bulk`, decodes strict JSON, maps validation and store errors to HTTP status codes, and keeps transport concerns out of the store.
- `internal/config`: loads runtime configuration from environment variables with local-development defaults.
- `cmd/api`: wires configuration, PostgreSQL connection pooling, the HTTP handler, and graceful server shutdown.

## Transaction And All-Or-Nothing Semantics

One bulk transfer request is processed inside one PostgreSQL transaction. That is the simplest correct implementation for this exercise because the requirement is all-or-nothing: the origin account should be debited only if every outgoing transfer can be recorded, and no transfer row should exist if the debit fails.

The transaction performs these operations as one unit:

1. Optionally create or lock the idempotency row.
2. Debit the origin account with an atomic conditional update.
3. Insert every outgoing transfer row with the same `bulk_request_id`.
4. Mark the idempotency row as succeeded, if an idempotency key was provided.
5. Commit.

If any non-persisted failure happens before commit, PostgreSQL rolls the transaction back and the database remains unchanged.

## Atomic Debit

The debit is protected by one conditional `UPDATE`:

```sql
UPDATE bank_accounts
SET balance_cents = balance_cents - $1,
    updated_at = now()
WHERE iban = $2
  AND bic = $3
  AND balance_cents >= $1
RETURNING id;
```

This makes the balance check and debit a single database write. Concurrent requests for the same account cannot both spend the same cents: PostgreSQL serializes conflicting row updates, and the `balance_cents >= total` predicate is rechecked by the database when the update runs.

If the update returns no row, the store checks whether the account exists. A missing account becomes `404`; an existing account with too little balance becomes `422`.

## Transaction Amount Sign

The account balance stores the current positive balance in cents. Outgoing transfers are inserted into `transactions.amount_cents` as negative values because they represent money leaving the account. The schema enforces this with `CHECK (amount_cents < 0)`.

That gives a ledger-like convention:

- Account balance debit: subtract the positive total from `bank_accounts.balance_cents`.
- Transaction row: store each outgoing transfer as `-amount_cents`.

## Idempotency

Idempotency is optional and controlled by the `Idempotency-Key` header. When present, the key is scoped by:

- `organization_iban`
- `organization_bic`
- `idempotency_key`

The database enforces this scope with a unique constraint. The request payload is also represented as a canonical hash of the normalized command, not the raw JSON bytes. For example, insignificant whitespace around text fields is trimmed before hashing, and equivalent amount strings such as `1.2` and `1.20` normalize to the same cents value.

Behavior:

- Same scoped key and same normalized payload returns a replay.
- Same scoped key and different normalized payload returns `409 idempotency_conflict`.
- Successful `204` outcomes are persisted with status `succeeded` and the `bulk_request_id`.
- Stable business failures are persisted with status `failed`; currently this includes `404 account_not_found` and `422 insufficient_funds`.
- Requests without an idempotency key are processed every time and do not create idempotency rows.

Persisting stable business failures makes retries deterministic. A client retry after an insufficient-funds response sees the same business outcome instead of racing with later balance changes.

## Concurrency Story

Concurrent retries with the same scoped idempotency key serialize through the idempotency row. The first request inserts the row with status `processing`; a concurrent request that sees the existing key locks the same row with `FOR UPDATE` and waits for the first transaction to finish before replaying the committed result or detecting a conflict.

Concurrent requests with different idempotency keys on the same account are protected by the atomic conditional debit. Multiple callers can race, but only requests whose `UPDATE ... WHERE balance_cents >= total RETURNING id` succeeds will commit. Others return insufficient funds without inserting transfer rows.

## Failure Modes

- Crash before commit: no partial debit or transfer rows are committed. A retry with the same idempotency key can run again because the idempotency row was not committed either.
- Crash after commit before HTTP response: the debit, transfer rows, and idempotency result are already durable. A retry with the same key and payload replays the stored result and avoids a second debit.
- Concurrent retries: same-key retries serialize on the idempotency row and replay the committed result.
- Insufficient funds: the debit update affects no rows, no transfers are inserted, and an idempotency key records the stable `422` failure.

## Tradeoffs

For this exercise, one transaction is the clearest way to satisfy all-or-nothing behavior while keeping the implementation small enough to review. It keeps the debit, transfer records, and idempotency result in one commit boundary.

In a production payment system with large batches, long external payment rails, or partial downstream failures, I would likely separate atomic acceptance or reservation from asynchronous per-transfer execution. A more complete design would use an outbox, durable bulk state, per-transfer idempotency, retry policies, reconciliation jobs, and operational tooling for stuck or ambiguous payments.

Simply processing each transfer independently would violate the all-or-nothing requirement unless the system first introduced a reservation or bulk state model. Without that model, the first few transfers could be written or sent before a later transfer fails, leaving the system with a partial bulk request and no clear way to undo external effects.
