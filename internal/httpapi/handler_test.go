package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/azamir911/transactional-bulk-transfer-service/internal/transfer"
)

func TestBulkTransfersSuccessReturnsNoContent(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, validRequestBody(), nil)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusNoContent, res.Body.String())
	}
	if res.Body.String() != "" {
		t.Fatalf("body=%q, want empty", res.Body.String())
	}
	if processor.calls != 1 {
		t.Fatalf("processor calls=%d, want 1", processor.calls)
	}
}

func TestBulkTransfersSuccessPassesIdempotencyKey(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	headers := map[string]string{"Idempotency-Key": "bulk-key-1"}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, validRequestBody(), headers)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusNoContent, res.Body.String())
	}
	if processor.idempotencyKey != "bulk-key-1" {
		t.Fatalf("idempotencyKey=%q, want %q", processor.idempotencyKey, "bulk-key-1")
	}
}

func TestBulkTransfersValidationErrorReturnsFieldErrors(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	body := strings.Replace(validRequestBody(), `"amount":"1.23"`, `"amount":"0.00"`, 1)
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, body, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}

	var got validationErrorResponse
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Error != "validation_failed" {
		t.Fatalf("error=%q, want validation_failed", got.Error)
	}
	if !hasResponseField(got.Fields, "credit_transfers[0].amount", "invalid_amount") {
		t.Fatalf("missing amount validation error; got %#v", got.Fields)
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersMalformedJSONReturnsBadRequest(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, `{"organization_bic":`, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	assertErrorCode(t, res, "malformed_json")
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersUnknownJSONFieldReturnsBadRequest(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	body := strings.Replace(validRequestBody(), `"credit_transfers":[`, `"unknown":true,"credit_transfers":[`, 1)
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, body, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersMultipleJSONObjectsReturnsBadRequest(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, validRequestBody()+`{}`, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersEmptyBodyReturnsBadRequest(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, "", nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	assertErrorCode(t, res, "invalid_request")
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersOversizedBodyReturnsBadRequest(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	body := strings.Repeat(" ", maxRequestBytes+1)
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, body, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersUnsupportedContentTypeReturnsUnsupportedMediaType(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	headers := map[string]string{"Content-Type": "text/plain"}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, validRequestBody(), headers)

	if res.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusUnsupportedMediaType, res.Body.String())
	}
	assertErrorCode(t, res, "unsupported_media_type")
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersWrongMethodReturnsMethodNotAllowed(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodGet, bulkTransfersPath, "", nil)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusMethodNotAllowed, res.Body.String())
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

func TestBulkTransfersProcessorErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "account_not_found",
			err:        transfer.ErrAccountNotFound,
			wantStatus: http.StatusNotFound,
			wantCode:   "account_not_found",
		},
		{
			name:       "idempotency_conflict",
			err:        transfer.ErrIdempotencyConflict,
			wantStatus: http.StatusConflict,
			wantCode:   "idempotency_conflict",
		},
		{
			name:       "insufficient_funds",
			err:        transfer.ErrInsufficientFunds,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "insufficient_funds",
		},
		{
			name:       "unexpected",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			processor := &fakeProcessor{err: tc.err}
			res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, validRequestBody(), nil)

			if res.Code != tc.wantStatus {
				t.Fatalf("status=%d, want %d; body=%q", res.Code, tc.wantStatus, res.Body.String())
			}
			assertErrorCode(t, res, tc.wantCode)
			if processor.calls != 1 {
				t.Fatalf("processor calls=%d, want 1", processor.calls)
			}
		})
	}
}

func TestBulkTransfersMalformedJSONDoesNotCallProcessor(t *testing.T) {
	t.Parallel()

	processor := &fakeProcessor{}
	res := performRequest(New(processor), http.MethodPost, bulkTransfersPath, `{`, nil)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d; body=%q", res.Code, http.StatusBadRequest, res.Body.String())
	}
	if processor.calls != 0 {
		t.Fatalf("processor calls=%d, want 0", processor.calls)
	}
}

type fakeProcessor struct {
	result         transfer.ProcessResult
	err            error
	calls          int
	cmd            transfer.Command
	idempotencyKey string
}

func (f *fakeProcessor) ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (transfer.ProcessResult, error) {
	f.calls++
	f.cmd = cmd
	f.idempotencyKey = idempotencyKey
	return f.result, f.err
}

func performRequest(handler http.Handler, method string, path string, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func validRequestBody() string {
	return `{"organization_bic":"OIVUSCLQXXX","organization_iban":"FR10474608000002006107XXXXX","credit_transfers":[{"amount":"1.23","currency":"EUR","counterparty_bic":"CRLYFRPPTOU","counterparty_iban":"EE383680981021245685","counterparty_name":"Bip Bip","description":"Wonderland/4410"}]}`
}

func assertErrorCode(t *testing.T, res *httptest.ResponseRecorder, want string) {
	t.Helper()

	var got errorResponse
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got.Error != want {
		t.Fatalf("error=%q, want %q", got.Error, want)
	}
}

func hasResponseField(fields []fieldErrorResponse, field string, code string) bool {
	for _, got := range fields {
		if got.Field == field && got.Code == code {
			return true
		}
	}
	return false
}
