package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	storepostgres "github.com/azamir911/transactional-bulk-transfer-service/internal/store/postgres"
	"github.com/azamir911/transactional-bulk-transfer-service/internal/transfer"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestProcessBulk_SuccessDebitsAndInsertsTransfers(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 10000)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")

	result, err := storepostgres.New(pool).ProcessBulk(ctx, cmd, "success-key")
	if err != nil {
		t.Fatalf("ProcessBulk returned error: %v", err)
	}
	if result.Replayed {
		t.Fatal("ProcessBulk returned Replayed=true for first request")
	}
	if result.BulkRequestID == "" {
		t.Fatal("ProcessBulk returned empty BulkRequestID")
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 9627 {
		t.Fatalf("balance=%d, want 9627", got)
	}

	rows := transactionRows(t, ctx, pool, iban, bic)
	if len(rows) != 2 {
		t.Fatalf("transactions=%d, want 2", len(rows))
	}
	if rows[0].amountCents != -123 || rows[1].amountCents != -250 {
		t.Fatalf("amounts=[%d %d], want [-123 -250]", rows[0].amountCents, rows[1].amountCents)
	}
	for _, row := range rows {
		if row.bulkRequestID != result.BulkRequestID {
			t.Fatalf("transaction bulk_request_id=%q, want %q", row.bulkRequestID, result.BulkRequestID)
		}
	}

	status, responseStatus, bulkRequestID := idempotencyState(t, ctx, pool, iban, bic, "success-key")
	if status != "succeeded" || responseStatus != 204 || bulkRequestID != result.BulkRequestID {
		t.Fatalf("idempotency state=(%q, %d, %q), want (succeeded, 204, %q)", status, responseStatus, bulkRequestID, result.BulkRequestID)
	}
}

func TestProcessBulk_InsufficientFundsLeavesDataUnchanged(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 100)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")

	_, err := storepostgres.New(pool).ProcessBulk(ctx, cmd, "insufficient-key")
	if !errors.Is(err, transfer.ErrInsufficientFunds) {
		t.Fatalf("ProcessBulk error=%v, want ErrInsufficientFunds", err)
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 100 {
		t.Fatalf("balance=%d, want 100", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
		t.Fatalf("transactions=%d, want 0", got)
	}

	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "insufficient-key")
	if status != "failed" || responseStatus != 422 {
		t.Fatalf("idempotency state=(%q, %d), want (failed, 422)", status, responseStatus)
	}
}

func TestProcessBulk_UnknownAccountFailsIdempotently(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testUnknownAccount(t, ctx, pool)
	cmd := testCommand(t, iban, bic, "1.23")

	_, err := storepostgres.New(pool).ProcessBulk(ctx, cmd, "unknown-account-key")
	if !errors.Is(err, transfer.ErrAccountNotFound) {
		t.Fatalf("ProcessBulk error=%v, want ErrAccountNotFound", err)
	}

	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
		t.Fatalf("transactions=%d, want 0", got)
	}

	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "unknown-account-key")
	if status != "failed" || responseStatus != 404 {
		t.Fatalf("idempotency state=(%q, %d), want (failed, 404)", status, responseStatus)
	}
}

func TestProcessBulk_FailedIdempotencyReplayDoesNotDebitOrInsert(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 100)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")
	store := storepostgres.New(pool)

	_, err := store.ProcessBulk(ctx, cmd, "failed-replay-key")
	if !errors.Is(err, transfer.ErrInsufficientFunds) {
		t.Fatalf("first ProcessBulk error=%v, want ErrInsufficientFunds", err)
	}
	_, err = store.ProcessBulk(ctx, cmd, "failed-replay-key")
	if !errors.Is(err, transfer.ErrInsufficientFunds) {
		t.Fatalf("second ProcessBulk error=%v, want ErrInsufficientFunds", err)
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 100 {
		t.Fatalf("balance=%d, want 100", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 0 {
		t.Fatalf("transactions=%d, want 0", got)
	}

	status, responseStatus, _ := idempotencyState(t, ctx, pool, iban, bic, "failed-replay-key")
	if status != "failed" || responseStatus != 422 {
		t.Fatalf("idempotency state=(%q, %d), want (failed, 422)", status, responseStatus)
	}
}

func TestProcessBulk_IdempotencyReplayDoesNotDebitTwice(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 10000)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")
	store := storepostgres.New(pool)

	first, err := store.ProcessBulk(ctx, cmd, "replay-key")
	if err != nil {
		t.Fatalf("first ProcessBulk returned error: %v", err)
	}
	second, err := store.ProcessBulk(ctx, cmd, "replay-key")
	if err != nil {
		t.Fatalf("second ProcessBulk returned error: %v", err)
	}

	if !second.Replayed {
		t.Fatal("second ProcessBulk returned Replayed=false")
	}
	if second.BulkRequestID != first.BulkRequestID {
		t.Fatalf("second BulkRequestID=%q, want %q", second.BulkRequestID, first.BulkRequestID)
	}
	if got := accountBalance(t, ctx, pool, iban, bic); got != 9627 {
		t.Fatalf("balance=%d, want 9627", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 2 {
		t.Fatalf("transactions=%d, want 2", got)
	}
}

func TestProcessBulk_ConcurrentDifferentIdempotencyKeysCannotOverdraw(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 500)
	cmd := testCommand(t, iban, bic, "1.00")
	store := storepostgres.New(pool)

	results := processBulkConcurrently(ctx, 10, func(index int) concurrentProcessBulkCall {
		return concurrentProcessBulkCall{
			store:          store,
			command:        cmd,
			idempotencyKey: "concurrent-overdraft-" + uuid.NewString(),
		}
	})

	var succeeded int
	var insufficientFunds int
	for _, result := range results {
		switch {
		case result.err == nil:
			succeeded++
			if result.result.Replayed {
				t.Fatal("ProcessBulk returned Replayed=true for unique idempotency key")
			}
			if result.result.BulkRequestID == "" {
				t.Fatal("ProcessBulk returned empty BulkRequestID")
			}
		case errors.Is(result.err, transfer.ErrInsufficientFunds):
			insufficientFunds++
		default:
			t.Fatalf("ProcessBulk returned unexpected error: %v", result.err)
		}
	}

	if succeeded != 5 || insufficientFunds != 5 {
		t.Fatalf("results=(succeeded=%d insufficient=%d), want (5, 5)", succeeded, insufficientFunds)
	}
	if got := accountBalance(t, ctx, pool, iban, bic); got != 0 {
		t.Fatalf("balance=%d, want 0", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 5 {
		t.Fatalf("transactions=%d, want 5", got)
	}
}

func TestProcessBulk_ConcurrentSameIdempotencyKeyReplaysSafely(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 1000)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")
	store := storepostgres.New(pool)

	const callerCount = 4
	results := processBulkConcurrently(ctx, callerCount, func(index int) concurrentProcessBulkCall {
		return concurrentProcessBulkCall{
			store:          store,
			command:        cmd,
			idempotencyKey: "concurrent-replay-key",
		}
	})

	var bulkRequestID string
	var replayed int
	for _, result := range results {
		if result.err != nil {
			t.Fatalf("ProcessBulk returned error: %v", result.err)
		}
		if result.result.BulkRequestID == "" {
			t.Fatal("ProcessBulk returned empty BulkRequestID")
		}
		if bulkRequestID == "" {
			bulkRequestID = result.result.BulkRequestID
		}
		if result.result.BulkRequestID != bulkRequestID {
			t.Fatalf("BulkRequestID=%q, want %q", result.result.BulkRequestID, bulkRequestID)
		}
		if result.result.Replayed {
			replayed++
		}
	}
	if replayed == 0 {
		t.Fatalf("replayed results=%d, want at least 1", replayed)
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 627 {
		t.Fatalf("balance=%d, want 627", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 2 {
		t.Fatalf("transactions=%d, want 2", got)
	}
}

func TestProcessBulk_EmptyIdempotencyKeyProcessesEveryTime(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 10000)
	cmd := testCommand(t, iban, bic, "1.23", "2.50")
	store := storepostgres.New(pool)

	first, err := store.ProcessBulk(ctx, cmd, "")
	if err != nil {
		t.Fatalf("first ProcessBulk returned error: %v", err)
	}
	second, err := store.ProcessBulk(ctx, cmd, "")
	if err != nil {
		t.Fatalf("second ProcessBulk returned error: %v", err)
	}
	if first.Replayed || second.Replayed {
		t.Fatalf("empty-key results Replayed=(%t, %t), want both false", first.Replayed, second.Replayed)
	}
	if first.BulkRequestID == "" || second.BulkRequestID == "" {
		t.Fatalf("BulkRequestID values must be populated: first=%q second=%q", first.BulkRequestID, second.BulkRequestID)
	}
	if first.BulkRequestID == second.BulkRequestID {
		t.Fatalf("BulkRequestID reused without idempotency key: %q", first.BulkRequestID)
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 9254 {
		t.Fatalf("balance=%d, want 9254", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 4 {
		t.Fatalf("transactions=%d, want 4", got)
	}
	if got := idempotencyRowCount(t, ctx, pool, iban, bic); got != 0 {
		t.Fatalf("idempotency rows=%d, want 0", got)
	}
}

func TestProcessBulk_IdempotencyConflictDoesNotDebit(t *testing.T) {
	ctx, pool := openTestPool(t)
	iban, bic := testAccount(t, ctx, pool, 10000)
	original := testCommand(t, iban, bic, "1.23")
	changed := testCommand(t, iban, bic, "1.24")
	store := storepostgres.New(pool)

	if _, err := store.ProcessBulk(ctx, original, "conflict-key"); err != nil {
		t.Fatalf("first ProcessBulk returned error: %v", err)
	}
	_, err := store.ProcessBulk(ctx, changed, "conflict-key")
	if !errors.Is(err, transfer.ErrIdempotencyConflict) {
		t.Fatalf("second ProcessBulk error=%v, want ErrIdempotencyConflict", err)
	}

	if got := accountBalance(t, ctx, pool, iban, bic); got != 9877 {
		t.Fatalf("balance=%d, want 9877", got)
	}
	if got := len(transactionRows(t, ctx, pool, iban, bic)); got != 1 {
		t.Fatalf("transactions=%d, want 1", got)
	}
}

func testUnknownAccount(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (string, string) {
	t.Helper()

	id := uuid.NewString()
	iban := "FR" + id
	bic := "BIC" + id[:8]

	cleanupTestData(t, ctx, pool, iban, bic)
	t.Cleanup(func() {
		cleanupTestData(t, context.Background(), pool, iban, bic)
	})

	return iban, bic
}

type concurrentProcessBulkCall struct {
	store          *storepostgres.Store
	command        transfer.Command
	idempotencyKey string
}

type concurrentProcessBulkResult struct {
	result transfer.ProcessResult
	err    error
}

func processBulkConcurrently(ctx context.Context, callerCount int, buildCall func(int) concurrentProcessBulkCall) []concurrentProcessBulkResult {
	start := make(chan struct{})
	results := make(chan concurrentProcessBulkResult, callerCount)

	var wg sync.WaitGroup
	wg.Add(callerCount)
	for i := 0; i < callerCount; i++ {
		call := buildCall(i)
		go func(call concurrentProcessBulkCall) {
			defer wg.Done()
			<-start

			result, err := call.store.ProcessBulk(ctx, call.command, call.idempotencyKey)
			results <- concurrentProcessBulkResult{result: result, err: err}
		}(call)
	}

	close(start)
	wg.Wait()
	close(results)

	collected := make([]concurrentProcessBulkResult, 0, callerCount)
	for result := range results {
		collected = append(collected, result)
	}
	return collected
}

func openTestPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://bulk:bulk@localhost:5432/bulk_transfers?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Skipf("PostgreSQL unavailable for store integration tests: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("PostgreSQL unavailable for store integration tests: %v", err)
	}
	requireSchema(t, ctx, pool)

	t.Cleanup(pool.Close)
	return ctx, pool
}

func requireSchema(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	for _, table := range []string{"bank_accounts", "transactions", "idempotency_keys"} {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+table).Scan(&exists); err != nil {
			t.Fatalf("check schema: %v", err)
		}
		if !exists {
			t.Skipf("PostgreSQL is reachable but migration schema is missing table %q", table)
		}
	}
}

func testAccount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, balanceCents int64) (string, string) {
	t.Helper()

	id := uuid.NewString()
	iban := "FR" + id
	bic := "BIC" + id[:8]

	cleanupTestData(t, ctx, pool, iban, bic)
	t.Cleanup(func() {
		cleanupTestData(t, context.Background(), pool, iban, bic)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO bank_accounts (organization_name, balance_cents, iban, bic)
		VALUES ($1, $2, $3, $4)
	`, "Store Test", balanceCents, iban, bic); err != nil {
		t.Fatalf("insert test account: %v", err)
	}
	return iban, bic
}

func cleanupTestData(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) {
	t.Helper()

	if _, err := pool.Exec(ctx, `
		DELETE FROM transactions
		WHERE bank_account_id IN (
			SELECT id
			FROM bank_accounts
			WHERE iban = $1
			  AND bic = $2
		)
	`, iban, bic); err != nil {
		t.Fatalf("cleanup transactions: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		DELETE FROM idempotency_keys
		WHERE organization_iban = $1
		  AND organization_bic = $2
	`, iban, bic); err != nil {
		t.Fatalf("cleanup idempotency keys: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		DELETE FROM bank_accounts
		WHERE iban = $1
		  AND bic = $2
	`, iban, bic); err != nil {
		t.Fatalf("cleanup bank accounts: %v", err)
	}
}

func testCommand(t *testing.T, iban string, bic string, amounts ...string) transfer.Command {
	t.Helper()

	transfers := make([]transfer.CreditTransferRequest, 0, len(amounts))
	for i, amount := range amounts {
		transfers = append(transfers, transfer.CreditTransferRequest{
			Amount:           amount,
			Currency:         "EUR",
			CounterpartyBIC:  "CRLYFRPPTOU",
			CounterpartyIBAN: "EE383680981021245685",
			CounterpartyName: "Bip Bip",
			Description:      "Store test transfer " + string(rune('A'+i)),
		})
	}

	cmd, err := transfer.BuildCommand(transfer.BulkRequest{
		OrganizationBIC:  bic,
		OrganizationIBAN: iban,
		CreditTransfers:  transfers,
	})
	if err != nil {
		t.Fatalf("BuildCommand returned error: %v", err)
	}
	return cmd
}

func accountBalance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) int64 {
	t.Helper()

	var balance int64
	if err := pool.QueryRow(ctx, `
		SELECT balance_cents
		FROM bank_accounts
		WHERE iban = $1
		  AND bic = $2
	`, iban, bic).Scan(&balance); err != nil {
		t.Fatalf("select account balance: %v", err)
	}
	return balance
}

type storedTransaction struct {
	amountCents   int64
	bulkRequestID string
}

func transactionRows(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) []storedTransaction {
	t.Helper()

	rows, err := pool.Query(ctx, `
		SELECT transactions.amount_cents, transactions.bulk_request_id::text
		FROM transactions
		JOIN bank_accounts ON bank_accounts.id = transactions.bank_account_id
		WHERE bank_accounts.iban = $1
		  AND bank_accounts.bic = $2
		ORDER BY transactions.id
	`, iban, bic)
	if err != nil {
		t.Fatalf("select transactions: %v", err)
	}
	defer rows.Close()

	var transactions []storedTransaction
	for rows.Next() {
		var row storedTransaction
		if err := rows.Scan(&row.amountCents, &row.bulkRequestID); err != nil {
			t.Fatalf("scan transaction: %v", err)
		}
		transactions = append(transactions, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate transactions: %v", err)
	}
	return transactions
}

func idempotencyRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string) int {
	t.Helper()

	var count int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM idempotency_keys
		WHERE organization_iban = $1
		  AND organization_bic = $2
	`, iban, bic).Scan(&count); err != nil {
		t.Fatalf("count idempotency rows: %v", err)
	}
	return count
}

func idempotencyState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, iban string, bic string, key string) (string, int64, string) {
	t.Helper()

	var status string
	var responseStatus sql.NullInt64
	var bulkRequestID sql.NullString
	if err := pool.QueryRow(ctx, `
		SELECT status, response_status, bulk_request_id::text
		FROM idempotency_keys
		WHERE organization_iban = $1
		  AND organization_bic = $2
		  AND idempotency_key = $3
	`, iban, bic, key).Scan(&status, &responseStatus, &bulkRequestID); err != nil {
		t.Fatalf("select idempotency state: %v", err)
	}
	if !responseStatus.Valid {
		t.Fatalf("idempotency response_status is NULL")
	}
	return status, responseStatus.Int64, bulkRequestID.String
}
