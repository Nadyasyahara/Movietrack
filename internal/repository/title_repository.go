package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"movietrack/internal/model"
)

// TitleRepository defines persistence operations for movies and series.
type TitleRepository interface {
	Create(ctx context.Context, title *model.Title, genreIDs []int64) error
	List(ctx context.Context, filter model.TitleFilter) ([]model.Title, int, error)
	GetByID(ctx context.Context, id int64) (*model.Title, error)
	Update(ctx context.Context, title *model.Title, genreIDs []int64) error
	Delete(ctx context.Context, id int64) error
}

type mysqlTitleRepo struct {
	db *sql.DB
}

// NewTitleRepository returns a MySQL-backed TitleRepository.
func NewTitleRepository(db *sql.DB) TitleRepository {
	return &mysqlTitleRepo{db: db}
}

func (r *mysqlTitleRepo) Create(ctx context.Context, title *model.Title, genreIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	query := `
		INSERT INTO titles (title, type, release_year, total_episodes, created_by)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := tx.ExecContext(ctx, query, title.Title, title.Type, title.ReleaseYear, title.TotalEpisodes, title.CreatedBy)
	if err != nil {
		return fmt.Errorf("insert title: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	title.ID = id

	if err := replaceTitleGenres(ctx, tx, title.ID, genreIDs); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create title: %w", err)
	}

	created, err := r.GetByID(ctx, title.ID)
	if err != nil {
		return err
	}
	*title = *created
	return nil
}

func (r *mysqlTitleRepo) List(ctx context.Context, filter model.TitleFilter) ([]model.Title, int, error) {
	whereClause, args := buildTitleFilterQuery(filter)

	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT t.id)
		FROM titles t
		LEFT JOIN title_genres tg ON tg.title_id = t.id
		%s
	`, whereClause)

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count titles: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := fmt.Sprintf(`
		SELECT
			t.id, t.title, t.type, t.release_year, t.total_episodes, t.created_by,
			COALESCE(ROUND(AVG(rv.rating), 2), 0) AS avg_rating,
			COUNT(DISTINCT rv.id) AS review_count,
			t.created_at
		FROM titles t
		LEFT JOIN title_genres tg ON tg.title_id = t.id
		LEFT JOIN reviews rv ON rv.title_id = t.id
		%s
		GROUP BY t.id
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	queryArgs := append(args, filter.Limit, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list titles: %w", err)
	}
	defer rows.Close()

	titles := make([]model.Title, 0)
	titleIDs := make([]int64, 0)
	for rows.Next() {
		t, err := scanTitleRow(rows)
		if err != nil {
			return nil, 0, err
		}
		titles = append(titles, t)
		titleIDs = append(titleIDs, t.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate titles: %w", err)
	}

	genreMap, err := r.fetchGenresByTitleIDs(ctx, titleIDs)
	if err != nil {
		return nil, 0, err
	}
	for i := range titles {
		if gs, ok := genreMap[titles[i].ID]; ok {
			titles[i].Genres = gs
		} else {
			titles[i].Genres = []model.Genre{}
		}
	}

	return titles, total, nil
}

func (r *mysqlTitleRepo) GetByID(ctx context.Context, id int64) (*model.Title, error) {
	query := `
		SELECT
			t.id, t.title, t.type, t.release_year, t.total_episodes, t.created_by,
			COALESCE(ROUND(AVG(rv.rating), 2), 0) AS avg_rating,
			COUNT(DISTINCT rv.id) AS review_count,
			t.created_at
		FROM titles t
		LEFT JOIN reviews rv ON rv.title_id = t.id
		WHERE t.id = ?
		GROUP BY t.id
	`
	row := r.db.QueryRowContext(ctx, query, id)
	t, err := scanTitleRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.NotFoundError("title not found")
		}
		return nil, err
	}

	genreMap, err := r.fetchGenresByTitleIDs(ctx, []int64{t.ID})
	if err != nil {
		return nil, err
	}
	if gs, ok := genreMap[t.ID]; ok {
		t.Genres = gs
	} else {
		t.Genres = []model.Genre{}
	}

	return &t, nil
}

func (r *mysqlTitleRepo) Update(ctx context.Context, title *model.Title, genreIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	query := `
		UPDATE titles
		SET title = ?, type = ?, release_year = ?, total_episodes = ?
		WHERE id = ?
	`
	res, err := tx.ExecContext(ctx, query, title.Title, title.Type, title.ReleaseYear, title.TotalEpisodes, title.ID)
	if err != nil {
		return fmt.Errorf("update title: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("title not found")
	}

	if err := replaceTitleGenres(ctx, tx, title.ID, genreIDs); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update title: %w", err)
	}
	return nil
}

func (r *mysqlTitleRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM titles WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete title: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("title not found")
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTitleRow(scanner rowScanner) (model.Title, error) {
	var t model.Title
	var createdBy sql.NullInt64
	err := scanner.Scan(
		&t.ID,
		&t.Title,
		&t.Type,
		&t.ReleaseYear,
		&t.TotalEpisodes,
		&createdBy,
		&t.AverageRating,
		&t.ReviewCount,
		&t.CreatedAt,
	)
	if err != nil {
		return model.Title{}, err
	}
	if createdBy.Valid {
		t.CreatedBy = &createdBy.Int64
	}
	return t, nil
}

func buildTitleFilterQuery(filter model.TitleFilter) (string, []any) {
	conditions := make([]string, 0)
	args := make([]any, 0)

	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		conditions = append(conditions, "LOWER(t.title) LIKE LOWER(?)")
	}
	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, "t.type = ?")
	}
	if filter.GenreID > 0 {
		args = append(args, filter.GenreID)
		conditions = append(conditions, "tg.genre_id = ?")
	}
	if filter.Year > 0 {
		args = append(args, filter.Year)
		conditions = append(conditions, "t.release_year = ?")
	}

	if len(conditions) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}

func replaceTitleGenres(ctx context.Context, tx *sql.Tx, titleID int64, genreIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM title_genres WHERE title_id = ?`, titleID); err != nil {
		return fmt.Errorf("clear title genres: %w", err)
	}
	if len(genreIDs) == 0 {
		return nil
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT IGNORE INTO title_genres (title_id, genre_id) VALUES (?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare insert title_genres: %w", err)
	}
	defer stmt.Close()

	for _, genreID := range genreIDs {
		if _, err := stmt.ExecContext(ctx, titleID, genreID); err != nil {
			if isForeignKeyViolation(err) {
				return model.BadRequestError("one or more genre_ids do not exist")
			}
			return fmt.Errorf("insert title_genre: %w", err)
		}
	}
	return nil
}

func (r *mysqlTitleRepo) fetchGenresByTitleIDs(ctx context.Context, titleIDs []int64) (map[int64][]model.Genre, error) {
	result := make(map[int64][]model.Genre)
	if len(titleIDs) == 0 {
		return result, nil
	}

	inClause, args := buildInClause(titleIDs)
	query := fmt.Sprintf(`
		SELECT tg.title_id, g.id, g.name
		FROM title_genres tg
		JOIN genres g ON g.id = tg.genre_id
		WHERE tg.title_id IN (%s)
		ORDER BY g.name ASC
	`, inClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch genres for titles: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var titleID int64
		var g model.Genre
		if err := rows.Scan(&titleID, &g.ID, &g.Name); err != nil {
			return nil, fmt.Errorf("scan title genre: %w", err)
		}
		result[titleID] = append(result[titleID], g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate title genres: %w", err)
	}
	return result, nil
}
