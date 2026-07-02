package transfer

import "errors"

var (
	ErrAccountNotFound     = errors.New("transfer: account not found")
	ErrInsufficientFunds   = errors.New("transfer: insufficient funds")
	ErrIdempotencyConflict = errors.New("transfer: idempotency conflict")
)

// ProcessResult describes the committed result of processing a bulk transfer.
type ProcessResult struct {
	Replayed      bool
	BulkRequestID string
}
