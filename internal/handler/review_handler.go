package handler

import (
	"net/http"

	"movietrack/internal/model"
	"movietrack/internal/service"
)

// ReviewHandler exposes CRUD endpoints for title ratings and reviews.
type ReviewHandler struct {
	reviews *service.ReviewService
}

// NewReviewHandler constructs a ReviewHandler.
func NewReviewHandler(reviews *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviews: reviews}
}

// Create handles POST /api/v1/titles/{id}/reviews.
func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := requireClaims(r)
	if err != nil {
		writeError(w, err)
		return
	}

	titleID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var req model.ReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	review, err := h.reviews.Create(r.Context(), claims.UserID, titleID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusCreated, "review created", review)
}

// ListByTitle handles GET /api/v1/titles/{id}/reviews.
func (h *ReviewHandler) ListByTitle(w http.ResponseWriter, r *http.Request) {
	titleID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	reviews, err := h.reviews.ListByTitle(r.Context(), titleID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "reviews fetched", reviews)
}

// Update handles PUT /api/v1/reviews/{id}.
func (h *ReviewHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var req model.ReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	review, err := h.reviews.Update(r.Context(), id, claims.UserID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "review updated", review)
}

// Delete handles DELETE /api/v1/reviews/{id}.
func (h *ReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.reviews.Delete(r.Context(), id, claims.UserID); err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, "review deleted", nil)
}
