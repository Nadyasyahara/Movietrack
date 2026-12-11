package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// Config holds application runtime and MySQL settings loaded from environment variables.
type Config struct {
	AppPort        string
	AppEnv         string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	JWTSecret      string
	JWTExpireHours time.Duration
}

// LoadConfig reads .env if present and returns populated Config with Laragon MySQL defaults.
func LoadConfig() (*Config, error) {
	// Ignore missing .env in production where environment variables are injected directly.
	_ = godotenv.Load()

	expireHours, err := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	if err != nil || expireHours <= 0 {
		return nil, fmt.Errorf("invalid JWT_EXPIRE_HOURS value")
	}

	// Validasi JWT_SECRET
	jwtSecret := getEnv("JWT_SECRET", "")

	if len(jwtSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	return &Config{
		AppPort:        getEnv("APP_PORT", "8080"),
		AppEnv:         getEnv("APP_ENV", "development"),
		DBHost:         getEnv("DB_HOST", "127.0.0.1"),
		DBPort:         getEnv("DB_PORT", "3306"),
		DBUser:         getEnv("DB_USER", "root"),
		DBPassword:     getEnvAllowEmpty("DB_PASSWORD", ""),
		DBName:         getEnv("DB_NAME", "movietrack"),
		JWTSecret:      jwtSecret,
		JWTExpireHours: time.Duration(expireHours) * time.Hour,
	}, nil
}

// ServerDSN builds a MySQL connection string without selecting a database (used to ensure DB exists).
func (c *Config) ServerDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/?parseTime=true&loc=Local&multiStatements=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort,
	)
}

// DSN builds the MySQL connection string for the configured database.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local&multiStatements=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

// NewMySQL opens a pooled MySQL connection and verifies connectivity.
func NewMySQL(cfg *Config) (*sql.DB, error) {
	if err := ensureDatabase(cfg); err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func ensureDatabase(cfg *Config) error {
	// Validate database name to prevent SQL injection.
	matched, err := regexp.MatchString(`^[a-zA-Z0-9_]+$`, cfg.DBName)
	if err != nil || !matched {
		return fmt.Errorf("invalid database name")
	}

	serverDB, err := sql.Open("mysql", cfg.ServerDSN())
	if err != nil {
		return fmt.Errorf("open mysql server: %w", err)
	}
	defer serverDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := serverDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping mysql server: %w", err)
	}

	query := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.DBName,
	)

	if _, err := serverDB.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create database %s: %w", cfg.DBName, err)
	}

	return nil
}

// RunMigrations ensures all required tables exist idempotently on startup.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	schemaSQL, err := os.ReadFile("migrations/001_init_schema.sql")
	if err != nil {
		return fmt.Errorf("read schema migration: %w", err)
	}

	if _, err := db.ExecContext(ctx, string(schemaSQL)); err != nil {
		return fmt.Errorf("execute schema migration: %w", err)
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvAllowEmpty(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
