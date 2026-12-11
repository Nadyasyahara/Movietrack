package handler

import (
	"math"
	"net/http"

	"movietrack/internal/model"
	"movietrack/internal/service"
)

// TitleHandler exposes CRUD endpoints for movies and series.
type TitleHandler struct {
	titles *service.TitleService
}

// NewTitleHandler constructs a TitleHandler.
func NewTitleHandler(titles *service.TitleService) *TitleHandler {
	return &TitleHandler{titles: titles}
}

// Create handles POST /api/v1/titles.
func (h *TitleHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req model.TitleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	title, err := h.titles.Create(r.Context(), claims.UserID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusCreated, "title created", title)
}

// List handles GET /api/v1/titles.
func (h *TitleHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := model.TitleFilter{
		Search:  r.URL.Query().Get("search"),
		Type:    model.TitleType(r.URL.Query().Get("type")),
		GenreID: parseInt64Query(r, "genre_id"),
		Year:    parseIntQuery(r, "year", 0),
		Page:    parseIntQuery(r, "page", 1),
		Limit:   parseIntQuery(r, "limit", 10),
	}

	titles, total, err := h.titles.List(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}

	limit := filter.Limit
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	meta := PaginationMeta{
		Page:       page,
		Limit:      limit,
		TotalItems: total,
		TotalPages: totalPages,
	}
	writeSuccessWithMeta(w, http.StatusOK, "titles fetched", titles, meta)
}

// GetByID handles GET /api/v1/titles/{id}.
func (h *TitleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	title, err := h.titles.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "title fetched", title)
}

// Update handles PUT /api/v1/titles/{id}.
func (h *TitleHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var req model.TitleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	title, err := h.titles.Update(r.Context(), id, claims.UserID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "title updated", title)
}

// Delete handles DELETE /api/v1/titles/{id}.
func (h *TitleHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.titles.Delete(r.Context(), id, claims.UserID); err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "title deleted", nil)
}
