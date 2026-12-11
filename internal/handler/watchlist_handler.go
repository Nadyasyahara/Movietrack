package handler

import (
	"net/http"

	"movietrack/internal/model"
	"movietrack/internal/service"
)

// WatchlistHandler exposes CRUD endpoints for a user's personal watchlist.
type WatchlistHandler struct {
	watchlist *service.WatchlistService
}

// NewWatchlistHandler constructs a WatchlistHandler.
func NewWatchlistHandler(watchlist *service.WatchlistService) *WatchlistHandler {
	return &WatchlistHandler{watchlist: watchlist}
}

// Add handles POST /api/v1/watchlist.
func (h *WatchlistHandler) Add(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req model.CreateWatchlistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item, err := h.watchlist.Add(r.Context(), claims.UserID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusCreated, "added to watchlist", item)
}

// List handles GET /api/v1/watchlist.
func (h *WatchlistHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	status := model.WatchStatus(r.URL.Query().Get("status"))
	items, err := h.watchlist.List(r.Context(), claims.UserID, status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "watchlist fetched", items)
}

// GetByID handles GET /api/v1/watchlist/{id}.
func (h *WatchlistHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	item, err := h.watchlist.GetByID(r.Context(), id, claims.UserID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "watchlist item fetched", item)
}

// Update handles PUT /api/v1/watchlist/{id}.
func (h *WatchlistHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var req model.UpdateWatchlistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item, err := h.watchlist.Update(r.Context(), id, claims.UserID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "watchlist item updated", item)
}

// Delete handles DELETE /api/v1/watchlist/{id}.
func (h *WatchlistHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.watchlist.Delete(r.Context(), id, claims.UserID); err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "removed from watchlist", nil)
}
