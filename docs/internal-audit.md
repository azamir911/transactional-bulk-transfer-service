# Internal Repository Audit

## Tracked files
```text
.env.example
.github/workflows/repository-audit.yml
.gitignore
AI_USAGE.md
DESIGN.md
Dockerfile
README.md
assets/README.original.md
assets/qonto_accounts.sqlite
assets/sample1.json
assets/sample2.json
cmd/api/main.go
docker-compose.yml
go.mod
go.sum
internal/config/config.go
internal/config/config_test.go
internal/httpapi/handler.go
internal/httpapi/handler_test.go
internal/money/money.go
internal/money/money_test.go
internal/store/postgres/store.go
internal/store/postgres/store_test.go
internal/transfer/process.go
internal/transfer/transfer.go
internal/transfer/transfer_test.go
migrations/001_init.sql
migrations/002_seed.sql
scripts/psql.sh
scripts/reset-db.sh
```

## Company and assignment references
```text
./AI_USAGE.md:3:Qonto explicitly encourages using AI during the test, but expects candidates to explain how it was used, challenged, and where its output was rejected or modified.
./AI_USAGE.md:22:- Asking for an implementation plan for validating and processing a Qonto bulk transfer request.
./DESIGN.md:3:This document explains the main technical decisions, tradeoffs, and production considerations for the Qonto bulk transfers service.
./.env.example:1:DATABASE_URL=postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable
./.env.example:2:POSTGRES_DB=qonto_bulk_transfers
./.env.example:3:POSTGRES_USER=qonto
./.env.example:4:POSTGRES_PASSWORD=qonto
./README.md:1:# Qonto Bulk Transfers
./README.md:3:Backend engineering skills test implementation in Go.
./README.md:5:The service exposes a bulk transfer API for moving money out of one Qonto bank account. It validates the request, computes the total amount, checks that the origin account has enough funds, debits the account, and records every outgoing transfer atomically. A bulk request is all-or-nothing: either every transfer is stored and the account is debited once, or nothing changes.
./README.md:42:postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable
./README.md:74:The PostgreSQL store tests use `DATABASE_URL` when set, otherwise they use the default local URL above. If PostgreSQL is not reachable, those integration tests skip themselves; for submission review, run them against the local database.
./README.md:87:DATABASE_URL='postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable' HTTP_ADDR=':8080' go run ./cmd/api
./.github/workflows/repository-audit.yml:48:            echo '## Company and assignment references'
./.github/workflows/repository-audit.yml:50:            grep -RInE 'Qonto|qonto|assignment|submission|skills test|home assessment|feedback' \
./docker-compose.yml:4:    container_name: qonto_bulk_transfers_postgres
./docker-compose.yml:6:      POSTGRES_DB: qonto_bulk_transfers
./docker-compose.yml:7:      POSTGRES_USER: qonto
./docker-compose.yml:8:      POSTGRES_PASSWORD: qonto
./docker-compose.yml:12:      - qonto-postgres-data:/var/lib/postgresql/data
./docker-compose.yml:15:      test: ["CMD-SHELL", "pg_isready -U qonto -d qonto_bulk_transfers"]
./docker-compose.yml:24:    container_name: qonto_bulk_transfers_api
./docker-compose.yml:26:      DATABASE_URL: postgres://qonto:qonto@postgres:5432/qonto_bulk_transfers?sslmode=disable
./docker-compose.yml:35:  qonto-postgres-data:
./Dockerfile:13:RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/qonto-api ./cmd/api
./Dockerfile:23:COPY --from=build /out/qonto-api /app/qonto-api
./Dockerfile:29:ENTRYPOINT ["/app/qonto-api"]
./go.mod:1:module qonto_bulk_transfers
./cmd/api/main.go:15:	"qonto_bulk_transfers/internal/config"
./cmd/api/main.go:16:	"qonto_bulk_transfers/internal/httpapi"
./cmd/api/main.go:17:	"qonto_bulk_transfers/internal/store/postgres"
./assets/README.original.md:3:At Qonto, we have a wide variety of customers. Some of them are big organizations that need to perform a large number of transfers. For example, paying the salaries of hundreds of employees at the end of the month.
./assets/README.original.md:7:Your mission, should you choose to accept it, is to write a web service to receive bulk transfer requests from a single Qonto account and:
./assets/README.original.md:8:1. Verify the validity of the request: whether the Qonto customer has enough funds for all the transfers in the request. If the customer does not have enough funds, the entire request should be denied;
./assets/README.original.md:28:Note that you're not expected to deliver a "perfect" solution. We are interested in your thought process, and the general problem solving approach, and we will consider all submissions even if incomplete/unfinished.
./assets/README.original.md:30:That said, if you'd like to take more time to improve, or "finish" your solution, feel free to do so (just let us know beforehand), and we will consider the final submission as well.
./assets/README.original.md:36:- `qonto_accounts.sqlite`: a sample SQLite database you can use.
./assets/README.original.md:45:  description: API for processing bulk transfer requests in Qonto
./assets/README.original.md:62:                  description: The BIC of the Qonto customer's organization.
./assets/README.original.md:66:                  description: The IBAN of the Qonto customer's organization.
./assets/README.original.md:110:You can use the provided `qonto_accounts.sqlite`. It contains the Qonto customer's account and transactions linked to them.
./assets/README.original.md:114:The schema of the provided `qonto_accounts.sqlite` is composed of two tables described below.
./scripts/psql.sh:4:docker compose exec postgres psql -U qonto -d qonto_bulk_transfers "$@"
./scripts/reset-db.sh:7:DB_NAME="qonto_bulk_transfers"
./scripts/reset-db.sh:8:DB_USER="qonto"
./internal/transfer/transfer.go:11:	"qonto_bulk_transfers/internal/money"
./internal/config/config.go:6:	defaultDatabaseURL = "postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable"
./internal/httpapi/handler_test.go:12:	"qonto_bulk_transfers/internal/transfer"
./internal/httpapi/handler.go:11:	"qonto_bulk_transfers/internal/transfer"
./internal/store/postgres/store_test.go:14:	storepostgres "qonto_bulk_transfers/internal/store/postgres"
./internal/store/postgres/store_test.go:15:	"qonto_bulk_transfers/internal/transfer"
./internal/store/postgres/store_test.go:367:		databaseURL = "postgres://qonto:qonto@localhost:5432/qonto_bulk_transfers?sslmode=disable"
./internal/store/postgres/store.go:12:	"qonto_bulk_transfers/internal/transfer"
```

## Transaction and concurrency signals
```text
./AI_USAGE.md:12:- Process one bulk request in one database transaction to preserve all-or-nothing semantics.
./AI_USAGE.md:13:- Implement idempotency with a canonical hash of the normalized command.
./AI_USAGE.md:25:- Asking for idempotency behavior and failure-mode analysis.
./AI_USAGE.md:26:- Asking for test ideas covering validation, insufficient funds, replay, idempotency conflict, and concurrent requests.
./AI_USAGE.md:33:- "Review this design specifically for race conditions across multiple load-balanced instances. Assume PostgreSQL, process crashes at any point, and do not rely on application-level mutexes."
./AI_USAGE.md:35:- "Challenge this idempotency design. Analyze crashes before commit, crashes after commit before HTTP response, concurrent retries with the same key, and the same key reused with a different payload."
./AI_USAGE.md:43:- Added missing idempotency tests instead of assuming the first implementation was enough.
./AI_USAGE.md:44:- Added concurrency tests for same idempotency key retries and different keys racing on the same account.
./DESIGN.md:8:- `internal/transfer`: owns the API request shape, validation, normalization into a command, canonical command hashing, and domain errors such as insufficient funds or idempotency conflict.
./DESIGN.md:9:- `internal/store/postgres`: persists a validated bulk command in PostgreSQL. It owns transactions, atomic debit, transfer insertion, and idempotency rows.
./DESIGN.md:16:One bulk transfer request is processed inside one PostgreSQL transaction. That is the simplest correct implementation for this exercise because the requirement is all-or-nothing: the origin account should be debited only if every outgoing transfer can be recorded, and no transfer row should exist if the debit fails.
./DESIGN.md:18:The transaction performs these operations as one unit:
./DESIGN.md:20:1. Optionally create or lock the idempotency row.
./DESIGN.md:21:2. Debit the origin account with an atomic conditional update.
./DESIGN.md:23:4. Mark the idempotency row as succeeded, if an idempotency key was provided.
./DESIGN.md:26:If any non-persisted failure happens before commit, PostgreSQL rolls the transaction back and the database remains unchanged.
./DESIGN.md:48:The account balance stores the current positive balance in cents. Outgoing transfers are inserted into `transactions.amount_cents` as negative values because they represent money leaving the account. The schema enforces this with `CHECK (amount_cents < 0)`.
./DESIGN.md:55:## Idempotency
./DESIGN.md:57:Idempotency is optional and controlled by the `Idempotency-Key` header. When present, the key is scoped by:
./DESIGN.md:61:- `idempotency_key`
./DESIGN.md:68:- Same scoped key and different normalized payload returns `409 idempotency_conflict`.
./DESIGN.md:71:- Requests without an idempotency key are processed every time and do not create idempotency rows.
./DESIGN.md:77:Concurrent retries with the same scoped idempotency key serialize through the idempotency row. The first request inserts the row with status `processing`; a concurrent request that sees the existing key locks the same row with `FOR UPDATE` and waits for the first transaction to finish before replaying the committed result or detecting a conflict.
./DESIGN.md:79:Concurrent requests with different idempotency keys on the same account are protected by the atomic conditional debit. Multiple callers can race, but only requests whose `UPDATE ... WHERE balance_cents >= total RETURNING id` succeeds will commit. Others return insufficient funds without inserting transfer rows.
./DESIGN.md:83:- Crash before commit: no partial debit or transfer rows are committed. A retry with the same idempotency key can run again because the idempotency row was not committed either.
./DESIGN.md:84:- Crash after commit before HTTP response: the debit, transfer rows, and idempotency result are already durable. A retry with the same key and payload replays the stored result and avoids a second debit.
./DESIGN.md:85:- Concurrent retries: same-key retries serialize on the idempotency row and replay the committed result.
./DESIGN.md:86:- Insufficient funds: the debit update affects no rows, no transfers are inserted, and an idempotency key records the stable `422` failure.
./DESIGN.md:90:For this exercise, one transaction is the clearest way to satisfy all-or-nothing behavior while keeping the implementation small enough to review. It keeps the debit, transfer records, and idempotency result in one commit boundary.
./DESIGN.md:92:In a production payment system with large batches, long external payment rails, or partial downstream failures, I would likely separate atomic acceptance or reservation from asynchronous per-transfer execution. A more complete design would use an outbox, durable bulk state, per-transfer idempotency, retry policies, reconciliation jobs, and operational tooling for stuck or ambiguous payments.
./README.md:5:The service exposes a bulk transfer API for moving money out of one Qonto bank account. It validates the request, computes the total amount, checks that the origin account has enough funds, debits the account, and records every outgoing transfer atomically. A bulk request is all-or-nothing: either every transfer is stored and the account is debited once, or nothing changes.
./README.md:103:Idempotency-Key: <client-generated-key>
./README.md:142:  -H 'Idempotency-Key: sample1-success' \
./README.md:148:Replay the same request with the same idempotency key:
./README.md:154:  -H 'Idempotency-Key: sample1-success' \
./README.md:166:  -H 'Idempotency-Key: sample2-insufficient' \
./README.md:181:- `409 Conflict`: the same organization IBAN, BIC, and `Idempotency-Key` were previously used with a different normalized payload.
./README.md:191:The extra time went into financial correctness, concurrency, idempotency, failure-mode handling, integration tests, and reproducible Docker execution.
./migrations/001_init.sql:14:CREATE TABLE transactions (
./migrations/001_init.sql:27:CREATE INDEX transactions_bank_account_id_created_at_idx
./migrations/001_init.sql:28:    ON transactions (bank_account_id, created_at);
./migrations/001_init.sql:30:CREATE INDEX transactions_bulk_request_id_idx
./migrations/001_init.sql:31:    ON transactions (bulk_request_id);
./migrations/001_init.sql:33:CREATE TABLE idempotency_keys (
./migrations/001_init.sql:37:    idempotency_key TEXT NOT NULL,
./migrations/001_init.sql:44:    UNIQUE (organization_iban, organization_bic, idempotency_key)
./.github/workflows/repository-audit.yml:56:            grep -RInE 'BeginTx|Commit\(|Rollback\(|FOR UPDATE|SERIALIZABLE|Idempotency|idempotency|mutex|sync\.|atomic|transaction' \
./assets/README.original.md:110:You can use the provided `qonto_accounts.sqlite`. It contains the Qonto customer's account and transactions linked to them.
./assets/README.original.md:126:### `transactions`
./assets/README.original.md:129:- `counterparty_name` *TEXT* Name of the counterparty of the transaction.
./assets/README.original.md:132:- `amount_cents` *INTEGER* Amount, in cents, of the transaction (negative for
./assets/README.original.md:134:- `amount_currency` *TEXT* Currency of the transaction (generally, EUR).
./assets/README.original.md:136:- `description` *TEXT* Description of the transaction.
./internal/transfer/process.go:8:	ErrIdempotencyConflict = errors.New("transfer: idempotency conflict")
./internal/httpapi/handler_test.go:32:func TestBulkTransfersSuccessPassesIdempotencyKey(t *testing.T) {
./internal/httpapi/handler_test.go:36:	headers := map[string]string{"Idempotency-Key": "bulk-key-1"}
./internal/httpapi/handler_test.go:42:	if processor.idempotencyKey != "bulk-key-1" {
./internal/httpapi/handler_test.go:43:		t.Fatalf("idempotencyKey=%q, want %q", processor.idempotencyKey, "bulk-key-1")
./internal/httpapi/handler_test.go:193:			name:       "idempotency_conflict",
./internal/httpapi/handler_test.go:194:			err:        transfer.ErrIdempotencyConflict,
./internal/httpapi/handler_test.go:196:			wantCode:   "idempotency_conflict",
./internal/httpapi/handler_test.go:250:	idempotencyKey string
./internal/httpapi/handler_test.go:253:func (f *fakeProcessor) ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (transfer.ProcessResult, error) {
./internal/httpapi/handler_test.go:256:	f.idempotencyKey = idempotencyKey
./internal/httpapi/handler.go:21:	ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (transfer.ProcessResult, error)
./internal/httpapi/handler.go:65:	_, err = h.processor.ProcessBulk(r.Context(), cmd, r.Header.Get("Idempotency-Key"))
./internal/httpapi/handler.go:108:	case errors.Is(err, transfer.ErrIdempotencyConflict):
./internal/httpapi/handler.go:109:		writeError(w, http.StatusConflict, "idempotency_conflict")
./internal/store/postgres/store_test.go:38:	rows := transactionRows(t, ctx, pool, iban, bic)
./internal/store/postgres/store_test.go:40:		t.Fatalf("transactions=%d, want 2", len(rows))
./internal/store/postgres/store_test.go:47:			t.Fatalf("transaction bulk_request_id=%q, want %q", row.bulkRequestID, result.BulkRequestID)
./internal/store/postgres/store_test.go:51:	status, responseStatus, bulkRequestID := idempotencyState(t, ctx, pool, iban, bic, "success-key")
./internal/store/postgres/store_test.go:53:		t.Fatalf("idempotency state=(%q, %d, %q), want (succeeded, 204, %q)", status, responseStatus, bulkRequestID, result.BulkRequestID)
./internal/store/postgres/store_test.go:70:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
./internal/store/postgres/store_test.go:71:		t.Fatalf("transactions=%d, want 0", got)
./internal/store/postgres/store_test.go:74:	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "insufficient-key")
./internal/store/postgres/store_test.go:76:		t.Fatalf("idempotency state=(%q, %d), want (failed, 422)", status, responseStatus)
./internal/store/postgres/store_test.go:90:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
./internal/store/postgres/store_test.go:91:		t.Fatalf("transactions=%d, want 0", got)
./internal/store/postgres/store_test.go:94:	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "unknown-account-key")
./internal/store/postgres/store_test.go:96:		t.Fatalf("idempotency state=(%q, %d), want (failed, 404)", status, responseStatus)
./internal/store/postgres/store_test.go:100:func TestProcessBulk_FailedIdempotencyReplayDoesNotDebitOrInsert(t *testing.T) {
./internal/store/postgres/store_test.go:118:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
./internal/store/postgres/store_test.go:119:		t.Fatalf("transactions=%d, want 0", got)
./internal/store/postgres/store_test.go:122:	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "failed-replay-key")
./internal/store/postgres/store_test.go:124:		t.Fatalf("idempotency state=(%q, %d), want (failed, 422)", status, responseStatus)
./internal/store/postgres/store_test.go:128:func TestProcessBulk_IdempotencyReplayDoesNotDebitTwice(t *testing.T) {
./internal/store/postgres/store_test.go:152:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 2 {
./internal/store/postgres/store_test.go:153:		t.Fatalf("transactions=%d, want 2", got)
./internal/store/postgres/store_test.go:157:func TestProcessBulk_ConcurrentDifferentIdempotencyKeysCannotOverdraw(t *testing.T) {
./internal/store/postgres/store_test.go:167:			idempotencyKey: "concurrent-overdraft-" + uuid.NewString(),
./internal/store/postgres/store_test.go:178:				t.Fatal("ProcessBulk returned Replayed=true for unique idempotency key")
./internal/store/postgres/store_test.go:196:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 5 {
./internal/store/postgres/store_test.go:197:		t.Fatalf("transactions=%d, want 5", got)
./internal/store/postgres/store_test.go:201:func TestProcessBulk_ConcurrentSameIdempotencyKeyReplaysSafely(t *testing.T) {
./internal/store/postgres/store_test.go:212:			idempotencyKey: "concurrent-replay-key",
./internal/store/postgres/store_test.go:242:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 2 {
./internal/store/postgres/store_test.go:243:		t.Fatalf("transactions=%d, want 2", got)
./internal/store/postgres/store_test.go:247:func TestProcessBulk_EmptyIdempotencyKeyProcessesEveryTime(t *testing.T) {
./internal/store/postgres/store_test.go:268:		t.Fatalf("BulkRequestID reused without idempotency key: %q", first.BulkRequestID)
./internal/store/postgres/store_test.go:274:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 4 {
./internal/store/postgres/store_test.go:275:		t.Fatalf("transactions=%d, want 4", got)
./internal/store/postgres/store_test.go:277:	if got := idempotencyRowCount(t, ctx, pool, iban, bic); got != 0 {
./internal/store/postgres/store_test.go:278:		t.Fatalf("idempotency rows=%d, want 0", got)
./internal/store/postgres/store_test.go:282:func TestProcessBulk_IdempotencyConflictDoesNotDebit(t *testing.T) {
./internal/store/postgres/store_test.go:293:	if !errors.Is(err, transfer.ErrIdempotencyConflict) {
./internal/store/postgres/store_test.go:294:		t.Fatalf("second ProcessBulk error=%v, want ErrIdempotencyConflict", err)
./internal/store/postgres/store_test.go:300:	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 1 {
./internal/store/postgres/store_test.go:301:		t.Fatalf("transactions=%d, want 1", got)
./internal/store/postgres/store_test.go:323:	idempotencyKey string
./internal/store/postgres/store_test.go:335:	var wg sync.WaitGroup
./internal/store/postgres/store_test.go:343:			result, err := call.store.ProcessBulk(ctx, call.command, call.idempotencyKey)
./internal/store/postgres/store_test.go:387:	for _, table := range []string{"bank_accounts", "transactions", "idempotency_keys"} {
./internal/store/postgres/store_test.go:423:		DELETE FROM transactions
./internal/store/postgres/store_test.go:431:		t.Fatalf("cleanup transactions: %v", err)
./internal/store/postgres/store_test.go:434:		DELETE FROM idempotency_keys
./internal/store/postgres/store_test.go:438:		t.Fatalf("cleanup idempotency keys: %v", err)
./internal/store/postgres/store_test.go:495:func transactionRows(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) []storedTransaction {
./internal/store/postgres/store_test.go:499:		SELECT transactions.amount_cents, transactions.bulk_request_id::text
./internal/store/postgres/store_test.go:500:		FROM transactions
./internal/store/postgres/store_test.go:501:		JOIN bank_accounts ON bank_accounts.id = transactions.bank_account_id
./internal/store/postgres/store_test.go:504:		ORDER BY transactions.id
./internal/store/postgres/store_test.go:507:		t.Fatalf("select transactions: %v", err)
./internal/store/postgres/store_test.go:511:	var transactions []storedTransaction
./internal/store/postgres/store_test.go:515:			t.Fatalf("scan transaction: %v", err)
./internal/store/postgres/store_test.go:517:		transactions = append(transactions, row)
./internal/store/postgres/store_test.go:520:		t.Fatalf("iterate transactions: %v", err)
./internal/store/postgres/store_test.go:522:	return transactions
./internal/store/postgres/store_test.go:525:func idempotencyRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) int {
./internal/store/postgres/store_test.go:531:		FROM idempotency_keys
./internal/store/postgres/store_test.go:535:		t.Fatalf("count idempotency rows: %v", err)
./internal/store/postgres/store_test.go:540:func idempotencyState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string, key string) (string, int64, string) {
./internal/store/postgres/store_test.go:548:		FROM idempotency_keys
./internal/store/postgres/store_test.go:551:		  AND idempotency_key = $3
./internal/store/postgres/store_test.go:553:		t.Fatalf("select idempotency state: %v", err)
./internal/store/postgres/store_test.go:556:		t.Fatalf("idempotency response_status is NULL")
./internal/store/postgres/store.go:16:	idempotencyStatusProcessing = "processing"
./internal/store/postgres/store.go:17:	idempotencyStatusSucceeded  = "succeeded"
./internal/store/postgres/store.go:18:	idempotencyStatusFailed     = "failed"
./internal/store/postgres/store.go:35:// ProcessBulk atomically debits the origin account and records every transfer.
./internal/store/postgres/store.go:36:func (s *Store) ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (result transfer.ProcessResult, err error) {
./internal/store/postgres/store.go:38:	if idempotencyKey != "" {
./internal/store/postgres/store.go:45:	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
./internal/store/postgres/store.go:47:		return transfer.ProcessResult{}, fmt.Errorf("begin transaction: %w", err)
./internal/store/postgres/store.go:55:		rollbackErr := tx.Rollback(ctx)
./internal/store/postgres/store.go:57:			err = fmt.Errorf("rollback transaction: %w", rollbackErr)
./internal/store/postgres/store.go:61:	if idempotencyKey != "" {
./internal/store/postgres/store.go:62:		inserted, err := insertIdempotencyKey(ctx, tx, cmd, idempotencyKey, requestHash)
./internal/store/postgres/store.go:67:			existing, err := lockIdempotencyKey(ctx, tx, cmd, idempotencyKey)
./internal/store/postgres/store.go:71:			result, err := replayIdempotencyResult(ctx, tx, existing, requestHash)
./internal/store/postgres/store.go:84:		if idempotencyKey != "" && errors.Is(err, transfer.ErrAccountNotFound) {
./internal/store/postgres/store.go:85:			return transfer.ProcessResult{}, commitBusinessFailure(ctx, tx, &committed, cmd, idempotencyKey, responseStatusNotFound, err)
./internal/store/postgres/store.go:87:		if idempotencyKey != "" && errors.Is(err, transfer.ErrInsufficientFunds) {
./internal/store/postgres/store.go:88:			return transfer.ProcessResult{}, commitBusinessFailure(ctx, tx, &committed, cmd, idempotencyKey, responseStatusUnprocessableEntity, err)
./internal/store/postgres/store.go:97:	if idempotencyKey != "" {
./internal/store/postgres/store.go:98:		if err := markIdempotencySucceeded(ctx, tx, cmd, idempotencyKey, bulkRequestID); err != nil {
./internal/store/postgres/store.go:103:	if err := tx.Commit(ctx); err != nil {
./internal/store/postgres/store.go:104:		return transfer.ProcessResult{}, fmt.Errorf("commit transaction: %w", err)
./internal/store/postgres/store.go:111:type idempotencyRecord struct {
./internal/store/postgres/store.go:118:func insertIdempotencyKey(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, requestHash string) (bool, error) {
./internal/store/postgres/store.go:121:		INSERT INTO idempotency_keys (
./internal/store/postgres/store.go:124:			idempotency_key,
./internal/store/postgres/store.go:129:		ON CONFLICT (organization_iban, organization_bic, idempotency_key) DO NOTHING
./internal/store/postgres/store.go:131:	`, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey, requestHash, idempotencyStatusProcessing).Scan(&id)
./internal/store/postgres/store.go:138:	return false, fmt.Errorf("insert idempotency key: %w", err)
./internal/store/postgres/store.go:141:func lockIdempotencyKey(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string) (idempotencyRecord, error) {
./internal/store/postgres/store.go:142:	var record idempotencyRecord
./internal/store/postgres/store.go:145:		FROM idempotency_keys
./internal/store/postgres/store.go:148:		  AND idempotency_key = $3
./internal/store/postgres/store.go:149:		FOR UPDATE
./internal/store/postgres/store.go:150:	`, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey).Scan(
./internal/store/postgres/store.go:157:		return idempotencyRecord{}, fmt.Errorf("lock idempotency key: %w", err)
./internal/store/postgres/store.go:162:func replayIdempotencyResult(ctx context.Context, tx pgx.Tx, record idempotencyRecord, requestHash string) (transfer.ProcessResult, error) {
./internal/store/postgres/store.go:164:		return transfer.ProcessResult{}, transfer.ErrIdempotencyConflict
./internal/store/postgres/store.go:168:	case idempotencyStatusSucceeded:
./internal/store/postgres/store.go:170:			return transfer.ProcessResult{}, errors.New("postgres store: succeeded idempotency row is missing bulk_request_id")
./internal/store/postgres/store.go:172:		if err := tx.Commit(ctx); err != nil {
./internal/store/postgres/store.go:173:			return transfer.ProcessResult{}, fmt.Errorf("commit replay transaction: %w", err)
./internal/store/postgres/store.go:176:	case idempotencyStatusFailed:
./internal/store/postgres/store.go:178:			return transfer.ProcessResult{}, errors.New("postgres store: failed idempotency row is missing response_status")
./internal/store/postgres/store.go:187:			return transfer.ProcessResult{}, fmt.Errorf("postgres store: unsupported failed idempotency response_status %d", record.responseStatus.Int64)
./internal/store/postgres/store.go:189:		if commitErr := tx.Commit(ctx); commitErr != nil {
./internal/store/postgres/store.go:190:			return transfer.ProcessResult{}, fmt.Errorf("commit failed replay transaction: %w", commitErr)
./internal/store/postgres/store.go:193:	case idempotencyStatusProcessing:
./internal/store/postgres/store.go:194:		return transfer.ProcessResult{}, errors.New("postgres store: idempotency key is still processing after row lock")
./internal/store/postgres/store.go:196:		return transfer.ProcessResult{}, fmt.Errorf("postgres store: unknown idempotency status %q", record.status)
./internal/store/postgres/store.go:238:			INSERT INTO transactions (
./internal/store/postgres/store.go:264:func markIdempotencySucceeded(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, bulkRequestID string) error {
./internal/store/postgres/store.go:266:		UPDATE idempotency_keys
./internal/store/postgres/store.go:273:		  AND idempotency_key = $6
./internal/store/postgres/store.go:274:	`, idempotencyStatusSucceeded, responseStatusNoContent, bulkRequestID, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey)
./internal/store/postgres/store.go:276:		return fmt.Errorf("mark idempotency succeeded: %w", err)
./internal/store/postgres/store.go:279:		return fmt.Errorf("mark idempotency succeeded: rows affected=%d", tag.RowsAffected())
./internal/store/postgres/store.go:284:func markIdempotencyFailed(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, responseStatus int) error {
./internal/store/postgres/store.go:286:		UPDATE idempotency_keys
./internal/store/postgres/store.go:292:		  AND idempotency_key = $5
./internal/store/postgres/store.go:294:	`, idempotencyStatusFailed, responseStatus, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey, idempotencyStatusProcessing)
./internal/store/postgres/store.go:296:		return fmt.Errorf("mark idempotency failed: %w", err)
./internal/store/postgres/store.go:299:		return fmt.Errorf("mark idempotency failed: rows affected=%d", tag.RowsAffected())
./internal/store/postgres/store.go:304:func commitBusinessFailure(ctx context.Context, tx pgx.Tx, committed *bool, cmd transfer.Command, idempotencyKey string, responseStatus int, businessErr error) error {
./internal/store/postgres/store.go:305:	if err := markIdempotencyFailed(ctx, tx, cmd, idempotencyKey, responseStatus); err != nil {
./internal/store/postgres/store.go:308:	if err := tx.Commit(ctx); err != nil {
./internal/store/postgres/store.go:309:		return fmt.Errorf("commit failed idempotency response: %w", err)
```

## Money representation signals
```text
./internal/money/money_test.go:13:		amount string
./internal/money/money_test.go:14:		want   int64
./internal/money/money_test.go:16:		{name: "integer", amount: "1", want: 100},
./internal/money/money_test.go:17:		{name: "one_cent", amount: "0.01", want: 1},
./internal/money/money_test.go:18:		{name: "ten_cents", amount: "0.10", want: 10},
./internal/money/money_test.go:19:		{name: "single_decimal_zero", amount: "1.0", want: 100},
./internal/money/money_test.go:20:		{name: "two_decimal_zeros", amount: "1.00", want: 100},
./internal/money/money_test.go:21:		{name: "single_decimal", amount: "14.5", want: 1450},
./internal/money/money_test.go:22:		{name: "two_decimals", amount: "14.50", want: 1450},
./internal/money/money_test.go:23:		{name: "large_integer", amount: "61238", want: 6123800},
./internal/money/money_test.go:24:		{name: "large_decimal", amount: "62251.50", want: 6225150},
./internal/money/money_test.go:25:		{name: "max_supported_cents", amount: "92233720368547758.07", want: maxInt64},
./internal/money/money_test.go:32:			got, err := ParseEURCents(tc.amount)
./internal/money/money_test.go:34:				t.Fatalf("ParseEURCents(%q) returned error: %v", tc.amount, err)
./internal/money/money_test.go:37:				t.Fatalf("ParseEURCents(%q)=%d, want %d", tc.amount, got, tc.want)
./internal/money/money_test.go:50:		want   int64
./internal/money/money_test.go:80:		amount string
./internal/money/money_test.go:82:		{name: "empty", amount: ""},
./internal/money/money_test.go:83:		{name: "single_space", amount: " "},
./internal/money/money_test.go:84:		{name: "trailing_dot", amount: "1."},
./internal/money/money_test.go:85:		{name: "leading_dot", amount: ".50"},
./internal/money/money_test.go:86:		{name: "comma_separator", amount: "1,23"},
./internal/money/money_test.go:87:		{name: "space_separator", amount: "1 000"},
./internal/money/money_test.go:88:		{name: "scientific_notation", amount: "1e2"},
./internal/money/money_test.go:89:		{name: "letters", amount: "abc"},
./internal/money/money_test.go:95:			assertParseErrorIs(t, tc.amount, ErrInvalidAmountFormat)
./internal/money/money_test.go:104:	for _, amount := range tests {
./internal/money/money_test.go:105:		amount := amount
./internal/money/money_test.go:106:		t.Run(amount, func(t *testing.T) {
./internal/money/money_test.go:108:			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
./internal/money/money_test.go:117:	for _, amount := range tests {
./internal/money/money_test.go:118:		amount := amount
./internal/money/money_test.go:119:		t.Run(amount, func(t *testing.T) {
./internal/money/money_test.go:121:			assertParseErrorIs(t, amount, ErrAmountNotPositive)
./internal/money/money_test.go:130:	for _, amount := range tests {
./internal/money/money_test.go:131:		amount := amount
./internal/money/money_test.go:132:		t.Run(amount, func(t *testing.T) {
./internal/money/money_test.go:134:			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
./internal/money/money_test.go:143:	for _, amount := range tests {
./internal/money/money_test.go:144:		amount := amount
./internal/money/money_test.go:145:		t.Run(amount, func(t *testing.T) {
./internal/money/money_test.go:147:			assertParseErrorIs(t, amount, ErrInvalidAmountFormat)
./internal/money/money_test.go:159:	for _, amount := range tests {
./internal/money/money_test.go:160:		amount := amount
./internal/money/money_test.go:161:		t.Run(amount, func(t *testing.T) {
./internal/money/money_test.go:163:			assertParseErrorIs(t, amount, ErrAmountOverflow)
./internal/money/money_test.go:173:		amounts []int64
./internal/money/money_test.go:174:		want    int64
./internal/money/money_test.go:176:		{name: "empty", amounts: nil, want: 0},
./internal/money/money_test.go:177:		{name: "single", amounts: []int64{100}, want: 100},
./internal/money/money_test.go:178:		{name: "multiple", amounts: []int64{100, 1450, 6225150}, want: 6226700},
./internal/money/money_test.go:185:			got, err := SumCents(tc.amounts)
./internal/money/money_test.go:187:				t.Fatalf("SumCents(%v) returned error: %v", tc.amounts, err)
./internal/money/money_test.go:190:				t.Fatalf("SumCents(%v)=%d, want %d", tc.amounts, got, tc.want)
./internal/money/money_test.go:201:		amounts []int64
./internal/money/money_test.go:203:		{name: "positive_overflow", amounts: []int64{maxInt64, 1}},
./internal/money/money_test.go:204:		{name: "negative_overflow", amounts: []int64{-maxInt64 - 1, -1}},
./internal/money/money_test.go:211:			_, err := SumCents(tc.amounts)
./internal/money/money_test.go:213:				t.Fatalf("SumCents(%v) error=%v, want errors.Is(..., ErrSumOverflow)", tc.amounts, err)
./internal/money/money_test.go:219:func assertParseErrorIs(t *testing.T, amount string, want error) {
./internal/money/money_test.go:222:	_, err := ParseEURCents(amount)
./internal/money/money_test.go:224:		t.Fatalf("ParseEURCents(%q) expected error, got nil", amount)
./internal/money/money_test.go:227:		t.Fatalf("ParseEURCents(%q) error=%v, want errors.Is(..., %v)", amount, err, want)
./internal/money/money.go:8:const maxInt64 = int64(^uint64(0) >> 1)
./internal/money/money.go:11:	// ErrInvalidAmountFormat means the amount does not match the accepted EUR format.
./internal/money/money.go:12:	ErrInvalidAmountFormat = errors.New("money: invalid amount format")
./internal/money/money.go:13:	// ErrAmountNotPositive means the parsed amount is zero or negative.
./internal/money/money.go:14:	ErrAmountNotPositive = errors.New("money: amount must be greater than zero")
./internal/money/money.go:15:	// ErrAmountOverflow means parsed cents cannot fit in int64.
./internal/money/money.go:16:	ErrAmountOverflow = errors.New("money: amount overflows int64 cents")
./internal/money/money.go:17:	// ErrSumOverflow means a sum of cents cannot fit in int64.
./internal/money/money.go:18:	ErrSumOverflow = errors.New("money: sum overflows int64")
./internal/money/money.go:21:// ParseEURCents converts a strictly formatted EUR amount string into integer cents.
./internal/money/money.go:22:func ParseEURCents(amount string) (int64, error) {
./internal/money/money.go:23:	if amount == "" {
./internal/money/money.go:24:		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:27:	var euros int64
./internal/money/money.go:28:	var cents int64
./internal/money/money.go:30:	var decimals int
./internal/money/money.go:33:	for i := 0; i < len(amount); i++ {
./internal/money/money.go:34:		ch := amount[i]
./internal/money/money.go:37:			digit := int64(ch - '0')
./internal/money/money.go:41:					return 0, fmt.Errorf("%w: %q", ErrAmountOverflow, amount)
./internal/money/money.go:47:			if decimals >= 2 {
./internal/money/money.go:48:				return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:50:			cents = cents*10 + digit
./internal/money/money.go:51:			decimals++
./internal/money/money.go:57:				return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:63:		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:67:		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:69:	if hasDot && decimals == 0 {
./internal/money/money.go:70:		return 0, fmt.Errorf("%w: %q", ErrInvalidAmountFormat, amount)
./internal/money/money.go:72:	if hasDot && decimals == 1 {
./internal/money/money.go:73:		cents *= 10
./internal/money/money.go:76:	if euros == 0 && cents == 0 {
./internal/money/money.go:77:		return 0, fmt.Errorf("%w: %q", ErrAmountNotPositive, amount)
./internal/money/money.go:79:	if euros > (maxInt64-cents)/100 {
./internal/money/money.go:80:		return 0, fmt.Errorf("%w: %q", ErrAmountOverflow, amount)
./internal/money/money.go:83:	return euros*100 + cents, nil
./internal/money/money.go:86:// SumCents sums cents values and detects int64 overflow.
./internal/money/money.go:87:func SumCents(amounts []int64) (int64, error) {
./internal/money/money.go:88:	var total int64
./internal/money/money.go:89:	for _, amount := range amounts {
./internal/money/money.go:90:		next := total + amount
./internal/money/money.go:91:		if (amount > 0 && next < total) || (amount < 0 && next > total) {
./internal/money/money.go:92:			return 0, fmt.Errorf("%w: current=%d add=%d", ErrSumOverflow, total, amount)
./internal/transfer/transfer.go:18:	codeInvalidAmount   = "invalid_amount"
./internal/transfer/transfer.go:32:	Amount           string `json:"amount"`
./internal/transfer/transfer.go:45:	TotalCents       int64
./internal/transfer/transfer.go:50:	AmountCents      int64
./internal/transfer/transfer.go:93:	amounts := make([]int64, 0, len(req.CreditTransfers))
./internal/transfer/transfer.go:99:		amountCents, amountOK := parseAmount(&fieldErrors, prefix+".amount", requestedTransfer.Amount)
./internal/transfer/transfer.go:109:		if !amountOK || !currencyOK {
./internal/transfer/transfer.go:113:		amounts = append(amounts, amountCents)
./internal/transfer/transfer.go:115:			AmountCents:      amountCents,
./internal/transfer/transfer.go:128:	totalCents, err := money.SumCents(amounts)
./internal/transfer/transfer.go:134:				Message: "total transfer amount overflows integer cents",
./internal/transfer/transfer.go:180:	TotalCents       int64               `json:"total_cents"`
./internal/transfer/transfer.go:184:	AmountCents      int64  `json:"amount_cents"`
./internal/transfer/transfer.go:200:func parseAmount(fieldErrors *[]FieldError, field string, value string) (int64, bool) {
./internal/transfer/transfer.go:206:	amountCents, err := money.ParseEURCents(value)
./internal/transfer/transfer.go:208:		return amountCents, true
./internal/transfer/transfer.go:211:		addFieldError(fieldErrors, field, codeOverflow, "amount overflows integer cents")
./internal/transfer/transfer.go:215:	addFieldError(fieldErrors, field, codeInvalidAmount, "amount must be a positive EUR amount")
./internal/transfer/transfer_test.go:16:		wantTotal     int64
./internal/transfer/transfer_test.go:95:			name: "invalid_amount_format",
./internal/transfer/transfer_test.go:99:			want: []fieldCode{{field: "credit_transfers[0].amount", code: "invalid_amount"}},
./internal/transfer/transfer_test.go:102:			name: "zero_amount",
./internal/transfer/transfer_test.go:106:			want: []fieldCode{{field: "credit_transfers[0].amount", code: "invalid_amount"}},
./internal/transfer/transfer_test.go:121:				{field: "credit_transfers[0].amount", code: "required"},
./internal/transfer/transfer_test.go:301:			name: "differs_when_amount_differs",
./internal/transfer/transfer_test.go:383:func validTransfer(amount string) CreditTransferRequest {
./internal/transfer/transfer_test.go:385:		Amount:           amount,
./internal/httpapi/handler_test.go:51:	body := strings.Replace(validRequestBody(), `"amount":"1.23"`, `"amount":"0.00"`, 1)
./internal/httpapi/handler_test.go:65:	if !hasResponseField(got.Fields, "credit_transfers[0].amount", "invalid_amount") {
./internal/httpapi/handler_test.go:66:		t.Fatalf("missing amount validation error; got %#v", got.Fields)
./internal/httpapi/handler_test.go:272:	return `{"organization_bic":"OIVUSCLQXXX","organization_iban":"FR10474608000002006107XXXXX","credit_transfers":[{"amount":"1.23","currency":"EUR","counterparty_bic":"CRLYFRPPTOU","counterparty_iban":"EE383680981021245685","counterparty_name":"Bip Bip","description":"Wonderland/4410"}]}`
./internal/store/postgres/store_test.go:42:	if rows[0].amountCents != -123 || rows[1].amountCents != -250 {
./internal/store/postgres/store_test.go:43:		t.Fatalf("amounts=[%d %d], want [-123 -250]", rows[0].amountCents, rows[1].amountCents)
./internal/store/postgres/store_test.go:398:func testAccount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, balanceCents int64) (string, string) {
./internal/store/postgres/store_test.go:411:		INSERT INTO bank_accounts (organization_name, balance_cents, iban, bic)
./internal/store/postgres/store_test.go:449:func testCommand(t *testing.T, iban string, bic string, amounts ...string) transfer.Command {
./internal/store/postgres/store_test.go:452:	transfers := make([]transfer.CreditTransferRequest, 0, len(amounts))
./internal/store/postgres/store_test.go:453:	for i, amount := range amounts {
./internal/store/postgres/store_test.go:455:			Amount:           amount,
./internal/store/postgres/store_test.go:475:func accountBalance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) int64 {
./internal/store/postgres/store_test.go:478:	var balance int64
./internal/store/postgres/store_test.go:480:		SELECT balance_cents
./internal/store/postgres/store_test.go:491:	amountCents   int64
./internal/store/postgres/store_test.go:499:		SELECT transactions.amount_cents, transactions.bulk_request_id::text
./internal/store/postgres/store_test.go:514:		if err := rows.Scan(&row.amountCents, &row.bulkRequestID); err != nil {
./internal/store/postgres/store_test.go:540:func idempotencyState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string, key string) (string, int64, string) {
./internal/store/postgres/store.go:119:	var id int64
./internal/store/postgres/store.go:200:func debitAccount(ctx context.Context, tx pgx.Tx, cmd transfer.Command) (int64, error) {
./internal/store/postgres/store.go:201:	var accountID int64
./internal/store/postgres/store.go:204:		SET balance_cents = balance_cents - $1,
./internal/store/postgres/store.go:208:		  AND balance_cents >= $1
./internal/store/postgres/store.go:235:func insertTransfers(ctx context.Context, tx pgx.Tx, accountID int64, bulkRequestID string, transfers []transfer.Transfer) error {
./internal/store/postgres/store.go:243:				amount_cents,
./internal/store/postgres/store.go:244:				amount_currency,
```

## Quality markers
```text
./.github/workflows/repository-audit.yml:68:            grep -RInE 'TODO|FIXME|HACK|panic\(|log\.Fatal|os\.Exit' \
./cmd/api/main.go:30:		log.Fatal(err)
```

## Validation
```text
$ gofmt -l .
$ go vet ./...
$ go test ./... -count=1
?   	qonto_bulk_transfers/cmd/api	[no test files]
ok  	qonto_bulk_transfers/internal/config	0.003s
ok  	qonto_bulk_transfers/internal/httpapi	0.017s
ok  	qonto_bulk_transfers/internal/money	0.005s
ok  	qonto_bulk_transfers/internal/store/postgres	0.008s
ok  	qonto_bulk_transfers/internal/transfer	0.003s
$ go test -race ./... -count=1
?   	qonto_bulk_transfers/cmd/api	[no test files]
ok  	qonto_bulk_transfers/internal/config	1.010s
ok  	qonto_bulk_transfers/internal/httpapi	1.074s
ok  	qonto_bulk_transfers/internal/money	1.010s
ok  	qonto_bulk_transfers/internal/store/postgres	1.017s
ok  	qonto_bulk_transfers/internal/transfer	1.009s
```
