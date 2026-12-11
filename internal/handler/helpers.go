package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"movietrack/internal/middleware"
	"movietrack/internal/model"
)

func parseIDParam(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, model.BadRequestError("invalid " + name + " parameter")
	}
	return id, nil
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return val
}

func parseInt64Query(r *http.Request, key string) int64 {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0
	}
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || val <= 0 {
		return 0
	}
	return val
}

func requireClaims(r *http.Request) (*middleware.Claims, error) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		return nil, model.UnauthorizedError("authentication required")
	}
	return claims, nil
}
