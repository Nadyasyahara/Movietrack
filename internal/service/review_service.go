package service

import (
	"context"
	"strings"

	"movietrack/internal/model"
	"movietrack/internal/repository"
)

// ReviewService manages user ratings and reviews for movies and series.
type ReviewService struct {
	reviews repository.ReviewRepository
	titles  repository.TitleRepository
}

// NewReviewService creates a new ReviewService.
func NewReviewService(reviews repository.ReviewRepository, titles repository.TitleRepository) *ReviewService {
	return &ReviewService{reviews: reviews, titles: titles}
}

// Create adds a new rating and review for a title.
func (s *ReviewService) Create(ctx context.Context, userID, titleID int64, req model.ReviewRequest) (*model.Review, error) {
	if req.Rating < 1 || req.Rating > 10 {
		return nil, model.BadRequestError("rating must be between 1 and 10")
	}
	if _, err := s.titles.GetByID(ctx, titleID); err != nil {
		return nil, err
	}

	review := &model.Review{
		UserID:  userID,
		TitleID: titleID,
		Rating:  req.Rating,
		Comment: strings.TrimSpace(req.Comment),
	}
	if err := s.reviews.Create(ctx, review); err != nil {
		return nil, err
	}
	return s.reviews.GetByID(ctx, review.ID)
}

// ListByTitle returns all reviews for a given movie or series.
func (s *ReviewService) ListByTitle(ctx context.Context, titleID int64) ([]model.Review, error) {
	if _, err := s.titles.GetByID(ctx, titleID); err != nil {
		return nil, err
	}
	return s.reviews.ListByTitle(ctx, titleID)
}

// Update modifies a review owned by the authenticated user.
func (s *ReviewService) Update(ctx context.Context, id, userID int64, req model.ReviewRequest) (*model.Review, error) {
	if req.Rating < 1 || req.Rating > 10 {
		return nil, model.BadRequestError("rating must be between 1 and 10")
	}

	existing, err := s.reviews.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.UserID != userID {
		return nil, model.ForbiddenError("you can only update your own review")
	}

	existing.Rating = req.Rating
	existing.Comment = strings.TrimSpace(req.Comment)
	if err := s.reviews.Update(ctx, existing); err != nil {
		return nil, err
	}
	return s.reviews.GetByID(ctx, existing.ID)
}

// Delete removes a review owned by the authenticated user.
func (s *ReviewService) Delete(ctx context.Context, id, userID int64) error {
	existing, err := s.reviews.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return model.ForbiddenError("you can only delete your own review")
	}
	return s.reviews.Delete(ctx, id)
}
