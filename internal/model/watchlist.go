package model

import "time"

// WatchStatus represents the user's progress status for a title.
type WatchStatus string

const (
	StatusPlanToWatch WatchStatus = "plan_to_watch"
	StatusWatching    WatchStatus = "watching"
	StatusCompleted   WatchStatus = "completed"
	StatusOnHold      WatchStatus = "on_hold"
	StatusDropped     WatchStatus = "dropped"
)

// IsValid reports whether the watch status is allowed.
func (s WatchStatus) IsValid() bool {
	switch s {
	case StatusPlanToWatch, StatusWatching, StatusCompleted, StatusOnHold, StatusDropped:
		return true
	default:
		return false
	}
}

// WatchlistItem tracks a user's personal progress for a movie or series.
type WatchlistItem struct {
	ID              int64       `json:"id"`
	UserID          int64       `json:"user_id"`
	TitleID         int64       `json:"title_id"`
	TitleName       string      `json:"title_name"`
	TitleType       TitleType   `json:"title_type"`
	TotalEpisodes   int         `json:"total_episodes"`
	Status          WatchStatus `json:"status"`
	WatchedEpisodes int         `json:"watched_episodes"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// CreateWatchlistRequest adds a title to the authenticated user's watchlist.
type CreateWatchlistRequest struct {
	TitleID         int64       `json:"title_id"`
	Status          WatchStatus `json:"status"`
	WatchedEpisodes int         `json:"watched_episodes"`
}

// UpdateWatchlistRequest updates watch status or episode progress on a watchlist entry.
type UpdateWatchlistRequest struct {
	Status          WatchStatus `json:"status"`
	WatchedEpisodes *int        `json:"watched_episodes"`
}
