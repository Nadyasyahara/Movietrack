package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"movietrack/internal/model"
)

// WatchlistRepository defines persistence operations for user watchlists.
type WatchlistRepository interface {
	Create(ctx context.Context, item *model.WatchlistItem) error
	ListByUser(ctx context.Context, userID int64, status model.WatchStatus) ([]model.WatchlistItem, error)
	GetByID(ctx context.Context, id int64) (*model.WatchlistItem, error)
	Update(ctx context.Context, item *model.WatchlistItem) error
	Delete(ctx context.Context, id, userID int64) error
}

type mysqlWatchlistRepo struct {
	db *sql.DB
}

// NewWatchlistRepository returns a MySQL-backed WatchlistRepository.
func NewWatchlistRepository(db *sql.DB) WatchlistRepository {
	return &mysqlWatchlistRepo{db: db}
}

func (r *mysqlWatchlistRepo) Create(ctx context.Context, item *model.WatchlistItem) error {
	query := `
		INSERT INTO watchlists (user_id, title_id, status, watched_episodes)
		VALUES (?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, item.UserID, item.TitleID, item.Status, item.WatchedEpisodes)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("title is already in your watchlist")
		}
		if isForeignKeyViolation(err) {
			return model.NotFoundError("title not found")
		}
		return fmt.Errorf("create watchlist item: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	created, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	*item = *created
	return nil
}

func (r *mysqlWatchlistRepo) ListByUser(ctx context.Context, userID int64, status model.WatchStatus) ([]model.WatchlistItem, error) {
	conditions := []string{"w.user_id = ?"}
	args := []any{userID}

	if status != "" {
		args = append(args, status)
		conditions = append(conditions, "w.status = ?")
	}

	query := fmt.Sprintf(`
		SELECT
			w.id, w.user_id, w.title_id,
			t.title, t.type, t.total_episodes,
			w.status, w.watched_episodes, w.updated_at
		FROM watchlists w
		JOIN titles t ON t.id = w.title_id
		WHERE %s
		ORDER BY w.updated_at DESC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list watchlist: %w", err)
	}
	defer rows.Close()

	items := make([]model.WatchlistItem, 0)
	for rows.Next() {
		item, err := scanWatchlistRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scan watchlist item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate watchlist: %w", err)
	}
	return items, nil
}

func (r *mysqlWatchlistRepo) GetByID(ctx context.Context, id int64) (*model.WatchlistItem, error) {
	query := `
		SELECT
			w.id, w.user_id, w.title_id,
			t.title, t.type, t.total_episodes,
			w.status, w.watched_episodes, w.updated_at
		FROM watchlists w
		JOIN titles t ON t.id = w.title_id
		WHERE w.id = ?
	`
	item, err := scanWatchlistRow(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.NotFoundError("watchlist item not found")
		}
		return nil, fmt.Errorf("get watchlist item: %w", err)
	}
	return &item, nil
}

func (r *mysqlWatchlistRepo) Update(ctx context.Context, item *model.WatchlistItem) error {
	query := `
		UPDATE watchlists
		SET status = ?, watched_episodes = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
	`
	res, err := r.db.ExecContext(ctx, query, item.Status, item.WatchedEpisodes, item.ID, item.UserID)
	if err != nil {
		return fmt.Errorf("update watchlist item: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("watchlist item not found")
	}

	updated, err := r.GetByID(ctx, item.ID)
	if err != nil {
		return err
	}
	*item = *updated
	return nil
}

func (r *mysqlWatchlistRepo) Delete(ctx context.Context, id, userID int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM watchlists WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete watchlist item: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("watchlist item not found")
	}
	return nil
}

func scanWatchlistRow(scanner rowScanner) (model.WatchlistItem, error) {
	var item model.WatchlistItem
	err := scanner.Scan(
		&item.ID,
		&item.UserID,
		&item.TitleID,
		&item.TitleName,
		&item.TitleType,
		&item.TotalEpisodes,
		&item.Status,
		&item.WatchedEpisodes,
		&item.UpdatedAt,
	)
	return item, err
}
