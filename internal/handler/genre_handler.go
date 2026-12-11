package handler

import (
	"net/http"

	"movietrack/internal/model"
	"movietrack/internal/service"
)

// GenreHandler exposes CRUD endpoints for genres.
type GenreHandler struct {
	genres *service.GenreService
}

// NewGenreHandler constructs a GenreHandler.
func NewGenreHandler(genres *service.GenreService) *GenreHandler {
	return &GenreHandler{genres: genres}
}

// Create handles POST /api/v1/genres.
func (h *GenreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.GenreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	genre, err := h.genres.Create(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusCreated, "genre created", genre)
}

// List handles GET /api/v1/genres.
func (h *GenreHandler) List(w http.ResponseWriter, r *http.Request) {
	genres, err := h.genres.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "genres fetched", genres)
}

// GetByID handles GET /api/v1/genres/{id}.
func (h *GenreHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	genre, err := h.genres.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "genre fetched", genre)
}

// Update handles PUT /api/v1/genres/{id}.
func (h *GenreHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var req model.GenreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	genre, err := h.genres.Update(r.Context(), id, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "genre updated", genre)
}

// Delete handles DELETE /api/v1/genres/{id}.
func (h *GenreHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.genres.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "genre deleted", nil)
}
