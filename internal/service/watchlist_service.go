package service

import (
	"context"

	"movietrack/internal/model"
	"movietrack/internal/repository"
)

// WatchlistService manages a user's personal film and series tracking collection.
type WatchlistService struct {
	watchlist repository.WatchlistRepository
	titles    repository.TitleRepository
}

// NewWatchlistService creates a new WatchlistService.
func NewWatchlistService(watchlist repository.WatchlistRepository, titles repository.TitleRepository) *WatchlistService {
	return &WatchlistService{watchlist: watchlist, titles: titles}
}

// Add appends a movie or series to the authenticated user's watchlist.
func (s *WatchlistService) Add(ctx context.Context, userID int64, req model.CreateWatchlistRequest) (*model.WatchlistItem, error) {
	if req.TitleID <= 0 {
		return nil, model.BadRequestError("title_id is required")
	}

	status := req.Status
	if status == "" {
		status = model.StatusPlanToWatch
	}
	if !status.IsValid() {
		return nil, model.BadRequestError("invalid watch status")
	}

	title, err := s.titles.GetByID(ctx, req.TitleID)
	if err != nil {
		return nil, err
	}

	watchedEpisodes, status, err := normalizeWatchProgress(req.WatchedEpisodes, title.TotalEpisodes, status)
	if err != nil {
		return nil, err
	}

	item := &model.WatchlistItem{
		UserID:          userID,
		TitleID:         title.ID,
		Status:          status,
		WatchedEpisodes: watchedEpisodes,
	}
	if err := s.watchlist.Create(ctx, item); err != nil {
		return nil, err
	}

	return s.watchlist.GetByID(ctx, item.ID)
}

// List returns the authenticated user's watchlist items optionally filtered by status.
func (s *WatchlistService) List(ctx context.Context, userID int64, status model.WatchStatus) ([]model.WatchlistItem, error) {
	if status != "" && !status.IsValid() {
		return nil, model.BadRequestError("invalid watch status filter")
	}
	return s.watchlist.ListByUser(ctx, userID, status)
}

// GetByID fetches a watchlist entry owned by the authenticated user.
func (s *WatchlistService) GetByID(ctx context.Context, id, userID int64) (*model.WatchlistItem, error) {
	item, err := s.watchlist.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.UserID != userID {
		return nil, model.ForbiddenError("you do not have access to this watchlist item")
	}
	return item, nil
}

// Update modifies status or episode progress on a watchlist item.
func (s *WatchlistService) Update(ctx context.Context, id, userID int64, req model.UpdateWatchlistRequest) (*model.WatchlistItem, error) {
	existing, err := s.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = existing.Status
	}
	if !status.IsValid() {
		return nil, model.BadRequestError("invalid watch status")
	}

	// Keep existing progress when watched_episodes is not provided.
	watched := existing.WatchedEpisodes
	if req.WatchedEpisodes != nil {
		watched = *req.WatchedEpisodes
	}

	watchedEpisodes, status, err := normalizeWatchProgress(
		watched,
		existing.TotalEpisodes,
		status,
	)
	if err != nil {
		return nil, err
	}

	existing.Status = status
	existing.WatchedEpisodes = watchedEpisodes

	if err := s.watchlist.Update(ctx, existing); err != nil {
		return nil, err
	}

	return s.watchlist.GetByID(ctx, existing.ID)
}

// Delete removes a watchlist entry owned by the authenticated user.
func (s *WatchlistService) Delete(ctx context.Context, id, userID int64) error {
	existing, err := s.GetByID(ctx, id, userID)
	if err != nil {
		return err
	}
	return s.watchlist.Delete(ctx, existing.ID, userID)
}

func normalizeWatchProgress(watched, total int, status model.WatchStatus) (int, model.WatchStatus, error) {
	if watched < 0 {
		return 0, status, model.BadRequestError("watched_episodes cannot be negative")
	}
	if watched > total {
		return 0, status, model.BadRequestError("watched_episodes cannot exceed total_episodes")
	}
	if status == model.StatusCompleted && watched < total {
		watched = total
	}
	if watched == total && total > 0 && status == model.StatusWatching {
		status = model.StatusCompleted
	}
	return watched, status, nil
}
