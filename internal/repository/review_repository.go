package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"movietrack/internal/model"
)

// ReviewRepository defines persistence operations for title reviews.
type ReviewRepository interface {
	Create(ctx context.Context, review *model.Review) error
	ListByTitle(ctx context.Context, titleID int64) ([]model.Review, error)
	GetByID(ctx context.Context, id int64) (*model.Review, error)
	Update(ctx context.Context, review *model.Review) error
	Delete(ctx context.Context, id int64) error
}

type mysqlReviewRepo struct {
	db *sql.DB
}

// NewReviewRepository returns a MySQL-backed ReviewRepository.
func NewReviewRepository(db *sql.DB) ReviewRepository {
	return &mysqlReviewRepo{db: db}
}

func (r *mysqlReviewRepo) Create(ctx context.Context, review *model.Review) error {
	query := `INSERT INTO reviews (user_id, title_id, rating, comment) VALUES (?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, review.UserID, review.TitleID, review.Rating, review.Comment)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("you have already reviewed this title")
		}
		if isForeignKeyViolation(err) {
			return model.NotFoundError("title not found")
		}
		return fmt.Errorf("create review: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	created, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	*review = *created
	return nil
}

func (r *mysqlReviewRepo) ListByTitle(ctx context.Context, titleID int64) ([]model.Review, error) {
	query := `
		SELECT r.id, r.user_id, u.username, r.title_id, r.rating, r.comment, r.created_at
		FROM reviews r
		JOIN users u ON u.id = r.user_id
		WHERE r.title_id = ?
		ORDER BY r.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, titleID)
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()

	reviews := make([]model.Review, 0)
	for rows.Next() {
		var rv model.Review
		if err := rows.Scan(
			&rv.ID, &rv.UserID, &rv.Username, &rv.TitleID,
			&rv.Rating, &rv.Comment, &rv.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}
		reviews = append(reviews, rv)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reviews: %w", err)
	}
	return reviews, nil
}

func (r *mysqlReviewRepo) GetByID(ctx context.Context, id int64) (*model.Review, error) {
	query := `
		SELECT r.id, r.user_id, u.username, r.title_id, r.rating, r.comment, r.created_at
		FROM reviews r
		JOIN users u ON u.id = r.user_id
		WHERE r.id = ?
	`
	var rv model.Review
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rv.ID, &rv.UserID, &rv.Username, &rv.TitleID,
		&rv.Rating, &rv.Comment, &rv.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.NotFoundError("review not found")
		}
		return nil, fmt.Errorf("get review: %w", err)
	}
	return &rv, nil
}

func (r *mysqlReviewRepo) Update(ctx context.Context, review *model.Review) error {
	query := `UPDATE reviews SET rating = ?, comment = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, review.Rating, review.Comment, review.ID)
	if err != nil {
		return fmt.Errorf("update review: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("review not found")
	}

	updated, err := r.GetByID(ctx, review.ID)
	if err != nil {
		return err
	}
	*review = *updated
	return nil
}

func (r *mysqlReviewRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete review: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("review not found")
	}
	return nil
}
