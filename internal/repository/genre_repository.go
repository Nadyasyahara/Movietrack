package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"movietrack/internal/model"
)

// GenreRepository defines persistence operations for genres.
type GenreRepository interface {
	Create(ctx context.Context, genre *model.Genre) error
	List(ctx context.Context) ([]model.Genre, error)
	GetByID(ctx context.Context, id int64) (*model.Genre, error)
	Update(ctx context.Context, genre *model.Genre) error
	Delete(ctx context.Context, id int64) error
	ExistsAll(ctx context.Context, ids []int64) (bool, error)
}

type mysqlGenreRepo struct {
	db *sql.DB
}

// NewGenreRepository returns a MySQL-backed GenreRepository.
func NewGenreRepository(db *sql.DB) GenreRepository {
	return &mysqlGenreRepo{db: db}
}

func (r *mysqlGenreRepo) Create(ctx context.Context, genre *model.Genre) error {
	res, err := r.db.ExecContext(ctx, `INSERT INTO genres (name) VALUES (?)`, genre.Name)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("genre already exists")
		}
		return fmt.Errorf("create genre: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	genre.ID = id
	return nil
}

func (r *mysqlGenreRepo) List(ctx context.Context) ([]model.Genre, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM genres ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}
	defer rows.Close()

	genres := make([]model.Genre, 0)
	for rows.Next() {
		var g model.Genre
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		genres = append(genres, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate genres: %w", err)
	}
	return genres, nil
}

func (r *mysqlGenreRepo) GetByID(ctx context.Context, id int64) (*model.Genre, error) {
	var g model.Genre
	err := r.db.QueryRowContext(ctx, `SELECT id, name FROM genres WHERE id = ?`, id).Scan(&g.ID, &g.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.NotFoundError("genre not found")
		}
		return nil, fmt.Errorf("get genre: %w", err)
	}
	return &g, nil
}

func (r *mysqlGenreRepo) Update(ctx context.Context, genre *model.Genre) error {
	res, err := r.db.ExecContext(ctx, `UPDATE genres SET name = ? WHERE id = ?`, genre.Name, genre.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("genre name already exists")
		}
		return fmt.Errorf("update genre: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("genre not found")
	}
	return nil
}

func (r *mysqlGenreRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM genres WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete genre: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("genre not found")
	}
	return nil
}

func (r *mysqlGenreRepo) ExistsAll(ctx context.Context, ids []int64) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	inClause, args := buildInClause(ids)
	query := fmt.Sprintf(`SELECT COUNT(DISTINCT id) FROM genres WHERE id IN (%s)`, inClause)

	var count int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return false, fmt.Errorf("check genre ids: %w", err)
	}
	return count == len(ids), nil
}
