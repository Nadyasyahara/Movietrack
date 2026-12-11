package service

import (
	"context"
	"strings"

	"movietrack/internal/model"
	"movietrack/internal/repository"
)

// GenreService manages movie and series genres.
type GenreService struct {
	genres repository.GenreRepository
}

// NewGenreService creates a new GenreService.
func NewGenreService(genres repository.GenreRepository) *GenreService {
	return &GenreService{genres: genres}
}

// Create validates and persists a new genre.
func (s *GenreService) Create(ctx context.Context, req model.GenreRequest) (*model.Genre, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 50 {
		return nil, model.BadRequestError("genre name must be between 2 and 50 characters")
	}

	genre := &model.Genre{Name: name}
	if err := s.genres.Create(ctx, genre); err != nil {
		return nil, err
	}
	return genre, nil
}

// List returns all genres ordered alphabetically.
func (s *GenreService) List(ctx context.Context) ([]model.Genre, error) {
	return s.genres.List(ctx)
}

// GetByID fetches a genre by ID.
func (s *GenreService) GetByID(ctx context.Context, id int64) (*model.Genre, error) {
	return s.genres.GetByID(ctx, id)
}

// Update modifies an existing genre.
func (s *GenreService) Update(ctx context.Context, id int64, req model.GenreRequest) (*model.Genre, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 50 {
		return nil, model.BadRequestError("genre name must be between 2 and 50 characters")
	}

	genre := &model.Genre{ID: id, Name: name}
	if err := s.genres.Update(ctx, genre); err != nil {
		return nil, err
	}
	return genre, nil
}

// Delete removes a genre by ID.
func (s *GenreService) Delete(ctx context.Context, id int64) error {
	return s.genres.Delete(ctx, id)
}
