package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
)

// ── Envelope types ───────────────────────────────────────────────────────────

type apiSuccess struct {
	Success   bool   `json:"success"`
	RequestID string `json:"requestId,omitempty"`
	Data      any    `json:"data,omitempty"`
}

type apiError struct {
	Success   bool        `json:"success"`
	RequestID string      `json:"requestId,omitempty"`
	Error     errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiValidationError struct {
	Success   bool                  `json:"success"`
	RequestID string                `json:"requestId,omitempty"`
	Error     validationErrorDetail `json:"error"`
}

type validationErrorDetail struct {
	Code    string                      `json:"code"`
	Message string                      `json:"message"`
	Errors  validators.ValidationErrors `json:"errors"`
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Log.Errorf("writeJSON: failed to encode response: %v", err)
	}
}

// writeSuccess writes {success: true, requestId: "...", data: ...}.
func writeSuccess(w http.ResponseWriter, r *http.Request, status int, data any) {
	writeJSON(w, status, apiSuccess{
		Success:   true,
		RequestID: middleware.GetReqID(r.Context()),
		Data:      data,
	})
}

// writeError writes {success: false, requestId: "...", error: {code, message}}.
func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, status, apiError{
		Success:   false,
		RequestID: middleware.GetReqID(r.Context()),
		Error:     errorDetail{Code: code, Message: message},
	})
}

// writeValidationError writes {success: false, requestId: "...", error: {code, message, errors: [...]}}.
func writeValidationError(w http.ResponseWriter, r *http.Request, err error) {
	var ve validators.ValidationErrors
	if errors.As(err, &ve) {
		writeJSON(w, http.StatusBadRequest, apiValidationError{
			Success:   false,
			RequestID: middleware.GetReqID(r.Context()),
			Error: validationErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
				Errors:  ve,
			},
		})
		return
	}
	writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
}
