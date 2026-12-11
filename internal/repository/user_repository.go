package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"movietrack/internal/model"
)

// UserRepository defines persistence operations for users.
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
}

type mysqlUserRepo struct {
	db *sql.DB
}

// NewUserRepository returns a MySQL-backed UserRepository.
func NewUserRepository(db *sql.DB) UserRepository {
	return &mysqlUserRepo{db: db}
}

func (r *mysqlUserRepo) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, user.Username, user.Email, user.PasswordHash)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("username or email already registered")
		}
		return fmt.Errorf("create user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}

	created, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	*user = *created
	return nil
}

func (r *mysqlUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?`
	return r.scanSingleUser(ctx, query, email)
}

func (r *mysqlUserRepo) GetByID(ctx context.Context, id int64) (*model.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE id = ?`
	return r.scanSingleUser(ctx, query, id)
}

func (r *mysqlUserRepo) scanSingleUser(ctx context.Context, query string, arg any) (*model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&u.ID,
		&u.Username,
		&u.Email,
		&u.PasswordHash,
		&u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.NotFoundError("user not found")
		}
		return nil, fmt.Errorf("query user: %w", err)
	}
	return &u, nil
}

func (r *mysqlUserRepo) Update(ctx context.Context, user *model.User) error {
	query := `UPDATE users SET username = ?, email = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, user.Username, user.Email, user.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ConflictError("username or email already taken")
		}
		return fmt.Errorf("update user: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return model.NotFoundError("user not found")
	}

	updated, err := r.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	*user = *updated
	return nil
}
