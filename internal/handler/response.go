package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"movietrack/internal/model"
)

// Envelope is the standardized JSON API response structure.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Error   string `json:"error,omitempty"`
}

// PaginationMeta holds paging metadata for list endpoints.
type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeSuccess(w http.ResponseWriter, status int, message string, data any) {
	writeJSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func writeSuccessWithMeta(w http.ResponseWriter, status int, message string, data any, meta any) {
	writeJSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func writeError(w http.ResponseWriter, err error) {
	var appErr *model.AppError
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Code, Envelope{
			Success: false,
			Error:   appErr.Message,
		})
		return
	}

	switch {
	case errors.Is(err, model.ErrBadRequest):
		writeJSON(w, http.StatusBadRequest, Envelope{Success: false, Error: err.Error()})
	case errors.Is(err, model.ErrUnauthorized):
		writeJSON(w, http.StatusUnauthorized, Envelope{Success: false, Error: err.Error()})
	case errors.Is(err, model.ErrForbidden):
		writeJSON(w, http.StatusForbidden, Envelope{Success: false, Error: err.Error()})
	case errors.Is(err, model.ErrNotFound):
		writeJSON(w, http.StatusNotFound, Envelope{Success: false, Error: err.Error()})
	case errors.Is(err, model.ErrConflict):
		writeJSON(w, http.StatusConflict, Envelope{Success: false, Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, Envelope{
			Success: false,
			Error:   "internal server error",
		})
	}
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MB max body
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return model.BadRequestError("request body must not be empty")
		}
		return model.BadRequestError("invalid JSON payload: " + err.Error())
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return model.BadRequestError("request body must contain only a single JSON object")
	}
	return nil
}
