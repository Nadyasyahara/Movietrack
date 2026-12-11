package model

import "time"

// TitleType distinguishes between movies and TV/web series.
type TitleType string

const (
	TitleTypeMovie  TitleType = "movie"
	TitleTypeSeries TitleType = "series"
)

// IsValid reports whether the title type is supported.
func (t TitleType) IsValid() bool {
	return t == TitleTypeMovie || t == TitleTypeSeries
}

// Title represents a movie or series entry in the MovieTrack catalog.
type Title struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Type          TitleType `json:"type"`
	ReleaseYear   int       `json:"release_year"`
	TotalEpisodes int       `json:"total_episodes"`
	CreatedBy     *int64    `json:"created_by,omitempty"`
	Genres        []Genre   `json:"genres"`
	AverageRating float64   `json:"average_rating"`
	ReviewCount   int       `json:"review_count"`
	CreatedAt     time.Time `json:"created_at"`
}

// TitleRequest is the payload for creating or updating a movie or series.
type TitleRequest struct {
	Title         string    `json:"title"`
	Type          TitleType `json:"type"`
	ReleaseYear   int       `json:"release_year"`
	TotalEpisodes int       `json:"total_episodes"`
	GenreIDs      []int64   `json:"genre_ids"`
}

// TitleFilter holds optional query filters and pagination parameters for listing titles.
type TitleFilter struct {
	Search  string
	Type    TitleType
	GenreID int64
	Year    int
	Page    int
	Limit   int
}
