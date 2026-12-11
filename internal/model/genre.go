package model

// Genre represents a film or series category.
type Genre struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// GenreRequest is the payload for creating or updating a genre.
type GenreRequest struct {
	Name string `json:"name"`
}
