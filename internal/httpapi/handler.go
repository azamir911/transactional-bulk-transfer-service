package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/azamir911/transactional-bulk-transfer-service/internal/transfer"
)

const (
	bulkTransfersPath = "/transfers/bulk"
	maxRequestBytes   = 1 << 20
)

// BulkProcessor is the store behavior needed by the HTTP API.
type BulkProcessor interface {
	ProcessBulk(ctx context.Context, cmd transfer.Command, idempotencyKey string) (transfer.ProcessResult, error)
}

// Handler serves the bulk transfer HTTP API.
type Handler struct {
	processor BulkProcessor
}

// New returns an HTTP handler for the bulk transfer API.
func New(processor BulkProcessor) *Handler {
	return &Handler{processor: processor}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != bulkTransfersPath {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "invalid_request")
		return
	}
	if !isJSONContentType(r.Header.Get("Content-Type")) {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type")
		return
	}

	req, ok := decodeBulkRequest(w, r)
	if !ok {
		return
	}

	cmd, err := transfer.BuildCommand(req)
	if err != nil {
		var validationError *transfer.ValidationError
		if errors.As(err, &validationError) {
			writeValidationError(w, validationError)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	_, err = h.processor.ProcessBulk(r.Context(), cmd, r.Header.Get("Idempotency-Key"))
	if err != nil {
		writeProcessError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeBulkRequest(w http.ResponseWriter, r *http.Request) (transfer.BulkRequest, bool) {
	var req transfer.BulkRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return transfer.BulkRequest{}, false
		}
		writeError(w, http.StatusBadRequest, "malformed_json")
		return transfer.BulkRequest{}, false
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return transfer.BulkRequest{}, false
	}

	return req, true
}

func isJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json"
}

func writeProcessError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, transfer.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "account_not_found")
	case errors.Is(err, transfer.ErrIdempotencyConflict):
		writeError(w, http.StatusConflict, "idempotency_conflict")
	case errors.Is(err, transfer.ErrInsufficientFunds):
		writeError(w, http.StatusUnprocessableEntity, "insufficient_funds")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

func writeValidationError(w http.ResponseWriter, err *transfer.ValidationError) {
	fields := make([]fieldErrorResponse, 0, len(err.Fields))
	for _, field := range err.Fields {
		fields = append(fields, fieldErrorResponse{
			Field:   field.Field,
			Code:    field.Code,
			Message: field.Message,
		})
	}

	writeJSON(w, http.StatusBadRequest, validationErrorResponse{
		Error:  "validation_failed",
		Fields: fields,
	})
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, errorResponse{Error: code})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type errorResponse struct {
	Error string `json:"error"`
}

type validationErrorResponse struct {
	Error  string               `json:"error"`
	Fields []fieldErrorResponse `json:"fields"`
}

type fieldErrorResponse struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}
