package service

import (
	"context"
	"strings"

	"movietrack/internal/model"
	"movietrack/internal/repository"
)

// TitleService handles business rules for movies and series.
type TitleService struct {
	titles repository.TitleRepository
	genres repository.GenreRepository
}

// NewTitleService creates a new TitleService.
func NewTitleService(titles repository.TitleRepository, genres repository.GenreRepository) *TitleService {
	return &TitleService{titles: titles, genres: genres}
}

// Create validates and saves a new movie or series with associated genres.
func (s *TitleService) Create(ctx context.Context, userID int64, req model.TitleRequest) (*model.Title, error) {
	normalizedTitle, episodes, genreIDs, err := validateTitleInput(req)
	if err != nil {
		return nil, err
	}
	if err := s.ensureGenresExist(ctx, genreIDs); err != nil {
		return nil, err
	}

	title := &model.Title{
		Title:         normalizedTitle,
		Type:          req.Type,
		ReleaseYear:   req.ReleaseYear,
		TotalEpisodes: episodes,
		CreatedBy:     &userID,
	}

	if err := s.titles.Create(ctx, title, genreIDs); err != nil {
		return nil, err
	}
	return title, nil
}

// List retrieves paginated titles matching optional filters.
func (s *TitleService) List(ctx context.Context, filter model.TitleFilter) ([]model.Title, int, error) {
	if filter.Type != "" && !filter.Type.IsValid() {
		return nil, 0, model.BadRequestError("type must be 'movie' or 'series'")
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}
	return s.titles.List(ctx, filter)
}

// GetByID fetches a single movie or series by ID.
func (s *TitleService) GetByID(ctx context.Context, id int64) (*model.Title, error) {
	return s.titles.GetByID(ctx, id)
}

// Update modifies an existing movie or series if permitted.
func (s *TitleService) Update(ctx context.Context, id, userID int64, req model.TitleRequest) (*model.Title, error) {
	existing, err := s.titles.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.CreatedBy != nil && *existing.CreatedBy != userID {
		return nil, model.ForbiddenError("you do not have permission to modify this title")
	}

	normalizedTitle, episodes, genreIDs, err := validateTitleInput(req)
	if err != nil {
		return nil, err
	}
	if err := s.ensureGenresExist(ctx, genreIDs); err != nil {
		return nil, err
	}

	existing.Title = normalizedTitle
	existing.Type = req.Type
	existing.ReleaseYear = req.ReleaseYear
	existing.TotalEpisodes = episodes

	if err := s.titles.Update(ctx, existing, genreIDs); err != nil {
		return nil, err
	}
	return s.titles.GetByID(ctx, id)
}

// Delete removes a movie or series if permitted.
func (s *TitleService) Delete(ctx context.Context, id, userID int64) error {
	existing, err := s.titles.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.CreatedBy != nil && *existing.CreatedBy != userID {
		return model.ForbiddenError("you do not have permission to delete this title")
	}
	return s.titles.Delete(ctx, id)
}

func validateTitleInput(req model.TitleRequest) (string, int, []int64, error) {
	title := strings.TrimSpace(req.Title)
	if len(title) < 1 || len(title) > 200 {
		return "", 0, nil, model.BadRequestError("title must be between 1 and 200 characters")
	}
	if !req.Type.IsValid() {
		return "", 0, nil, model.BadRequestError("type must be 'movie' or 'series'")
	}
	if req.ReleaseYear < 1888 || req.ReleaseYear > 2100 {
		return "", 0, nil, model.BadRequestError("release_year must be between 1888 and 2100")
	}

	episodes := req.TotalEpisodes
	if req.Type == model.TitleTypeMovie {
		if episodes <= 0 {
			episodes = 1
		} else if episodes != 1 {
			return "", 0, nil, model.BadRequestError("movie total_episodes must be 1")
		}
	} else if episodes < 1 {
		return "", 0, nil, model.BadRequestError("series total_episodes must be at least 1")
	}

	return title, episodes, dedupeInt64(req.GenreIDs), nil
}

func (s *TitleService) ensureGenresExist(ctx context.Context, genreIDs []int64) error {
	if len(genreIDs) == 0 {
		return nil
	}
	ok, err := s.genres.ExistsAll(ctx, genreIDs)
	if err != nil {
		return err
	}
	if !ok {
		return model.BadRequestError("one or more genre_ids do not exist")
	}
	return nil
}

func dedupeInt64(values []int64) []int64 {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, v := range values {
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}
