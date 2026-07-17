package transfer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/azamir911/transactional-bulk-transfer-service/internal/money"
)

const currencyEUR = "EUR"

const (
	codeRequired        = "required"
	codeInvalidAmount   = "invalid_amount"
	codeInvalidCurrency = "invalid_currency"
	codeOverflow        = "overflow"
)

// BulkRequest is the JSON-decoding shape for a bulk transfer request.
type BulkRequest struct {
	OrganizationBIC  string                  `json:"organization_bic"`
	OrganizationIBAN string                  `json:"organization_iban"`
	CreditTransfers  []CreditTransferRequest `json:"credit_transfers"`
}

// CreditTransferRequest is the JSON-decoding shape for one requested transfer.
type CreditTransferRequest struct {
	Amount           string `json:"amount"`
	Currency         string `json:"currency"`
	CounterpartyBIC  string `json:"counterparty_bic"`
	CounterpartyIBAN string `json:"counterparty_iban"`
	CounterpartyName string `json:"counterparty_name"`
	Description      string `json:"description"`
}

// Command is a validated, normalized bulk transfer command.
type Command struct {
	OrganizationBIC  string
	OrganizationIBAN string
	Transfers        []Transfer
	TotalCents       int64
}

// Transfer is one normalized transfer in a validated command.
type Transfer struct {
	AmountCents      int64
	Currency         string
	CounterpartyBIC  string
	CounterpartyIBAN string
	CounterpartyName string
	Description      string
}

// FieldError describes one invalid request field.
type FieldError struct {
	Field   string
	Code    string
	Message string
}

// ValidationError carries all field-level validation failures for a request.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Fields) == 0 {
		return "validation failed"
	}
	if len(e.Fields) == 1 {
		fieldError := e.Fields[0]
		return fmt.Sprintf("validation failed: %s %s", fieldError.Field, fieldError.Code)
	}
	return fmt.Sprintf("validation failed: %d field errors", len(e.Fields))
}

// BuildCommand validates req and returns its normalized command representation.
func BuildCommand(req BulkRequest) (Command, error) {
	var fieldErrors []FieldError

	organizationBIC := requireText(&fieldErrors, "organization_bic", req.OrganizationBIC)
	organizationIBAN := requireText(&fieldErrors, "organization_iban", req.OrganizationIBAN)

	if len(req.CreditTransfers) == 0 {
		addFieldError(&fieldErrors, "credit_transfers", codeRequired, "credit_transfers must contain at least one transfer")
	}

	transfers := make([]Transfer, 0, len(req.CreditTransfers))
	amounts := make([]int64, 0, len(req.CreditTransfers))

	for i, requestedTransfer := range req.CreditTransfers {
		prefix := fmt.Sprintf("credit_transfers[%d]", i)
		errCountBeforeTransfer := len(fieldErrors)

		amountCents, amountOK := parseAmount(&fieldErrors, prefix+".amount", requestedTransfer.Amount)
		currencyOK := validateCurrency(&fieldErrors, prefix+".currency", requestedTransfer.Currency)
		counterpartyBIC := requireText(&fieldErrors, prefix+".counterparty_bic", requestedTransfer.CounterpartyBIC)
		counterpartyIBAN := requireText(&fieldErrors, prefix+".counterparty_iban", requestedTransfer.CounterpartyIBAN)
		counterpartyName := requireText(&fieldErrors, prefix+".counterparty_name", requestedTransfer.CounterpartyName)
		description := requireText(&fieldErrors, prefix+".description", requestedTransfer.Description)

		if len(fieldErrors) != errCountBeforeTransfer {
			continue
		}
		if !amountOK || !currencyOK {
			continue
		}

		amounts = append(amounts, amountCents)
		transfers = append(transfers, Transfer{
			AmountCents:      amountCents,
			Currency:         currencyEUR,
			CounterpartyBIC:  counterpartyBIC,
			CounterpartyIBAN: counterpartyIBAN,
			CounterpartyName: counterpartyName,
			Description:      description,
		})
	}

	if len(fieldErrors) > 0 {
		return Command{}, &ValidationError{Fields: fieldErrors}
	}

	totalCents, err := money.SumCents(amounts)
	if err != nil {
		if errors.Is(err, money.ErrSumOverflow) {
			return Command{}, &ValidationError{Fields: []FieldError{{
				Field:   "credit_transfers",
				Code:    codeOverflow,
				Message: "total transfer amount overflows integer cents",
			}}}
		}
		return Command{}, err
	}

	return Command{
		OrganizationBIC:  organizationBIC,
		OrganizationIBAN: organizationIBAN,
		Transfers:        transfers,
		TotalCents:       totalCents,
	}, nil
}

// CanonicalHash returns a stable SHA-256 hash of the normalized command.
func (c Command) CanonicalHash() (string, error) {
	canonicalTransfers := make([]canonicalTransfer, 0, len(c.Transfers))
	for _, transfer := range c.Transfers {
		canonicalTransfers = append(canonicalTransfers, canonicalTransfer{
			AmountCents:      transfer.AmountCents,
			Currency:         transfer.Currency,
			CounterpartyBIC:  transfer.CounterpartyBIC,
			CounterpartyIBAN: transfer.CounterpartyIBAN,
			CounterpartyName: transfer.CounterpartyName,
			Description:      transfer.Description,
		})
	}

	payload, err := json.Marshal(canonicalCommand{
		OrganizationBIC:  c.OrganizationBIC,
		OrganizationIBAN: c.OrganizationIBAN,
		Transfers:        canonicalTransfers,
		TotalCents:       c.TotalCents,
	})
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}

type canonicalCommand struct {
	OrganizationBIC  string              `json:"organization_bic"`
	OrganizationIBAN string              `json:"organization_iban"`
	Transfers        []canonicalTransfer `json:"credit_transfers"`
	TotalCents       int64               `json:"total_cents"`
}

type canonicalTransfer struct {
	AmountCents      int64  `json:"amount_cents"`
	Currency         string `json:"currency"`
	CounterpartyBIC  string `json:"counterparty_bic"`
	CounterpartyIBAN string `json:"counterparty_iban"`
	CounterpartyName string `json:"counterparty_name"`
	Description      string `json:"description"`
}

func requireText(fieldErrors *[]FieldError, field string, value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		addFieldError(fieldErrors, field, codeRequired, field+" is required")
	}
	return trimmed
}

func parseAmount(fieldErrors *[]FieldError, field string, value string) (int64, bool) {
	if strings.TrimSpace(value) == "" {
		addFieldError(fieldErrors, field, codeRequired, field+" is required")
		return 0, false
	}

	amountCents, err := money.ParseEURCents(value)
	if err == nil {
		return amountCents, true
	}
	if errors.Is(err, money.ErrAmountOverflow) {
		addFieldError(fieldErrors, field, codeOverflow, "amount overflows integer cents")
		return 0, false
	}

	addFieldError(fieldErrors, field, codeInvalidAmount, "amount must be a positive EUR amount")
	return 0, false
}

func validateCurrency(fieldErrors *[]FieldError, field string, value string) bool {
	if strings.TrimSpace(value) == "" {
		addFieldError(fieldErrors, field, codeRequired, field+" is required")
		return false
	}
	if value != currencyEUR {
		addFieldError(fieldErrors, field, codeInvalidCurrency, "currency must be EUR")
		return false
	}
	return true
}

func addFieldError(fieldErrors *[]FieldError, field string, code string, message string) {
	*fieldErrors = append(*fieldErrors, FieldError{
		Field:   field,
		Code:    code,
		Message: message,
	})
}
