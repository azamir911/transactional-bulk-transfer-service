package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/azamir911/transactional-bulk-transfer-service/internal/transfer"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	idempotencyStatusProcessing = "processing"
	idempotencyStatusSucceeded  = "succeeded"
	idempotencyStatusFailed     = "failed"

	responseStatusNoContent           = 204
	responseStatusNotFound            = 404
	responseStatusUnprocessableEntity = 422
)

// Store persists validated bulk transfer commands in PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

// New returns a PostgreSQL-backed transfer store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// ProcessBulk atomically debits the origin account and records every transfer.
func (s *Store) ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (result transfer.ProcessResult, err error) {
	var requestHash string
	if idempotencyKey != "" {
		requestHash, err = cmd.CanonicalHash()
		if err != nil {
			return transfer.ProcessResult{}, fmt.Errorf("compute canonical request hash: %w", err)
		}
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return transfer.ProcessResult{}, fmt.Errorf("begin transaction: %w", err)
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		rollbackErr := tx.Rollback(ctx)
		if rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) && err == nil {
			err = fmt.Errorf("rollback transaction: %w", rollbackErr)
		}
	}()

	if idempotencyKey != "" {
		inserted, err := insertIdempotencyKey(ctx, tx, cmd, idempotencyKey, requestHash)
		if err != nil {
			return transfer.ProcessResult{}, err
		}
		if !inserted {
			existing, err := lockIdempotencyKey(ctx, tx, cmd, idempotencyKey)
			if err != nil {
				return transfer.ProcessResult{}, err
			}
			result, err := replayIdempotencyResult(ctx, tx, existing, requestHash)
			if err != nil {
				return transfer.ProcessResult{}, err
			}
			committed = true
			return result, nil
		}
	}

	bulkRequestID := uuid.NewString()

	accountID, err := debitAccount(ctx, tx, cmd)
	if err != nil {
		if idempotencyKey != "" && errors.Is(err, transfer.ErrAccountNotFound) {
			return transfer.ProcessResult{}, commitBusinessFailure(ctx, tx, &committed, cmd, idempotencyKey, responseStatusNotFound, err)
		}
		if idempotencyKey != "" && errors.Is(err, transfer.ErrInsufficientFunds) {
			return transfer.ProcessResult{}, commitBusinessFailure(ctx, tx, &committed, cmd, idempotencyKey, responseStatusUnprocessableEntity, err)
		}
		return transfer.ProcessResult{}, err
	}

	if err := insertTransfers(ctx, tx, accountID, bulkRequestID, cmd.Transfers); err != nil {
		return transfer.ProcessResult{}, err
	}

	if idempotencyKey != "" {
		if err := markIdempotencySucceeded(ctx, tx, cmd, idempotencyKey, bulkRequestID); err != nil {
			return transfer.ProcessResult{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return transfer.ProcessResult{}, fmt.Errorf("commit transaction: %w", err)
	}
	committed = true

	return transfer.ProcessResult{BulkRequestID: bulkRequestID}, nil
}

type idempotencyRecord struct {
	requestHash    string
	status         string
	responseStatus sql.NullInt64
	bulkRequestID  sql.NullString
}

func insertIdempotencyKey(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, requestHash string) (bool, error) {
	var id int64
	err := tx.QueryRow(ctx, `
		INSERT INTO idempotency_keys (
			organization_iban,
			organization_bic,
			idempotency_key,
			request_hash,
			status
		)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (organization_iban, organization_bic, idempotency_key) DO NOTHING
		RETURNING id
	`, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey, requestHash, idempotencyStatusProcessing).Scan(&id)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return false, fmt.Errorf("insert idempotency key: %w", err)
}

func lockIdempotencyKey(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string) (idempotencyRecord, error) {
	var record idempotencyRecord
	err := tx.QueryRow(ctx, `
		SELECT request_hash, status, response_status, bulk_request_id::text
		FROM idempotency_keys
		WHERE organization_iban = $1
		  AND organization_bic = $2
		  AND idempotency_key = $3
		FOR UPDATE
	`, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey).Scan(
		&record.requestHash,
		&record.status,
		&record.responseStatus,
		&record.bulkRequestID,
	)
	if err != nil {
		return idempotencyRecord{}, fmt.Errorf("lock idempotency key: %w", err)
	}
	return record, nil
}

func replayIdempotencyResult(ctx context.Context, tx pgx.Tx, record idempotencyRecord, requestHash string) (transfer.ProcessResult, error) {
	if record.requestHash != requestHash {
		return transfer.ProcessResult{}, transfer.ErrIdempotencyConflict
	}

	switch record.status {
	case idempotencyStatusSucceeded:
		if !record.bulkRequestID.Valid || record.bulkRequestID.String == "" {
			return transfer.ProcessResult{}, errors.New("postgres store: succeeded idempotency row is missing bulk_request_id")
		}
		if err := tx.Commit(ctx); err != nil {
			return transfer.ProcessResult{}, fmt.Errorf("commit replay transaction: %w", err)
		}
		return transfer.ProcessResult{Replayed: true, BulkRequestID: record.bulkRequestID.String}, nil
	case idempotencyStatusFailed:
		if !record.responseStatus.Valid {
			return transfer.ProcessResult{}, errors.New("postgres store: failed idempotency row is missing response_status")
		}
		var err error
		switch record.responseStatus.Int64 {
		case responseStatusNotFound:
			err = transfer.ErrAccountNotFound
		case responseStatusUnprocessableEntity:
			err = transfer.ErrInsufficientFunds
		default:
			return transfer.ProcessResult{}, fmt.Errorf("postgres store: unsupported failed idempotency response_status %d", record.responseStatus.Int64)
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return transfer.ProcessResult{}, fmt.Errorf("commit failed replay transaction: %w", commitErr)
		}
		return transfer.ProcessResult{Replayed: true}, err
	case idempotencyStatusProcessing:
		return transfer.ProcessResult{}, errors.New("postgres store: idempotency key is still processing after row lock")
	default:
		return transfer.ProcessResult{}, fmt.Errorf("postgres store: unknown idempotency status %q", record.status)
	}
}

func debitAccount(ctx context.Context, tx pgx.Tx, cmd transfer.Command) (int64, error) {
	var accountID int64
	err := tx.QueryRow(ctx, `
		UPDATE bank_accounts
		SET balance_cents = balance_cents - $1,
		    updated_at = now()
		WHERE iban = $2
		  AND bic = $3
		  AND balance_cents >= $1
		RETURNING id
	`, cmd.TotalCents, cmd.OrganizationIBAN, cmd.OrganizationBIC).Scan(&accountID)
	if err == nil {
		return accountID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("debit bank account: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM bank_accounts
			WHERE iban = $1
			  AND bic = $2
		)
	`, cmd.OrganizationIBAN, cmd.OrganizationBIC).Scan(&exists); err != nil {
		return 0, fmt.Errorf("check bank account existence: %w", err)
	}
	if !exists {
		return 0, transfer.ErrAccountNotFound
	}
	return 0, transfer.ErrInsufficientFunds
}

func insertTransfers(ctx context.Context, tx pgx.Tx, accountID int64, bulkRequestID string, transfers []transfer.Transfer) error {
	for _, requestedTransfer := range transfers {
		if _, err := tx.Exec(ctx, `
			INSERT INTO transactions (
				bank_account_id,
				counterparty_name,
				counterparty_iban,
				counterparty_bic,
				amount_cents,
				amount_currency,
				description,
				bulk_request_id
			)
			VALUES ($1, $2, $3, $4, $5, 'EUR', $6, $7::uuid)
		`,
			accountID,
			requestedTransfer.CounterpartyName,
			requestedTransfer.CounterpartyIBAN,
			requestedTransfer.CounterpartyBIC,
			-requestedTransfer.AmountCents,
			requestedTransfer.Description,
			bulkRequestID,
		); err != nil {
			return fmt.Errorf("insert transfer: %w", err)
		}
	}
	return nil
}

func markIdempotencySucceeded(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, bulkRequestID string) error {
	tag, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET status = $1,
		    response_status = $2,
		    bulk_request_id = $3::uuid,
		    updated_at = now()
		WHERE organization_iban = $4
		  AND organization_bic = $5
		  AND idempotency_key = $6
	`, idempotencyStatusSucceeded, responseStatusNoContent, bulkRequestID, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey)
	if err != nil {
		return fmt.Errorf("mark idempotency succeeded: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("mark idempotency succeeded: rows affected=%d", tag.RowsAffected())
	}
	return nil
}

func markIdempotencyFailed(ctx context.Context, tx pgx.Tx, cmd transfer.Command, idempotencyKey string, responseStatus int) error {
	tag, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET status = $1,
		    response_status = $2,
		    updated_at = now()
		WHERE organization_iban = $3
		  AND organization_bic = $4
		  AND idempotency_key = $5
		  AND status = $6
	`, idempotencyStatusFailed, responseStatus, cmd.OrganizationIBAN, cmd.OrganizationBIC, idempotencyKey, idempotencyStatusProcessing)
	if err != nil {
		return fmt.Errorf("mark idempotency failed: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("mark idempotency failed: rows affected=%d", tag.RowsAffected())
	}
	return nil
}

func commitBusinessFailure(ctx context.Context, tx pgx.Tx, committed *bool, cmd transfer.Command, idempotencyKey string, responseStatus int, businessErr error) error {
	if err := markIdempotencyFailed(ctx, tx, cmd, idempotencyKey, responseStatus); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit failed idempotency response: %w", err)
	}
	*committed = true
	return businessErr
}
