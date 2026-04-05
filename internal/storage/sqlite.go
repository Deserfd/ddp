package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/Deserfd/ddp/internal/model"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(dbPath string) (*Repository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	repo := &Repository{db: db}
	if err := repo.initSchema(context.Background()); err != nil {
		db.Close()
		return nil, err
	}

	return repo, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) initSchema(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS honeytokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL,
    target TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL,
    content_hash TEXT NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    login TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    status TEXT NOT NULL,
    last_check_at TEXT,
    last_known_mtime TEXT,
    last_known_atime TEXT,
    notes TEXT NOT NULL DEFAULT ''
);
`

	if _, err := r.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("initialize schema: %w", err)
	}

	return nil
}

func (r *Repository) InsertToken(ctx context.Context, token *model.Honeytoken) error {
	const query = `
INSERT INTO honeytokens (
    type, target, name, path, content_hash, password, url, login,
    created_at, updated_at, status, last_check_at, last_known_mtime, last_known_atime, notes
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`

	result, err := r.db.ExecContext(
		ctx,
		query,
		token.Type,
		token.Target,
		token.Name,
		token.Path,
		token.ContentHash,
		token.Password,
		token.URL,
		token.Login,
		formatTime(token.CreatedAt),
		formatTime(token.UpdatedAt),
		token.Status,
		formatTimePtr(token.LastCheckAt),
		formatTimePtr(token.LastKnownMTime),
		formatTimePtr(token.LastKnownATime),
		token.Notes,
	)
	if err != nil {
		return fmt.Errorf("insert token: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("read inserted id: %w", err)
	}

	token.ID = id
	return nil
}

func (r *Repository) ListTokens(ctx context.Context) ([]model.Honeytoken, error) {
	const query = `
SELECT id, type, target, name, path, content_hash, password, url, login,
       created_at, updated_at, status, last_check_at, last_known_mtime, last_known_atime, notes
FROM honeytokens
ORDER BY id ASC
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list tokens: %w", err)
	}
	defer rows.Close()

	var tokens []model.Honeytoken
	for rows.Next() {
		token, err := scanToken(rows)
		if err != nil {
			return nil, err
		}

		tokens = append(tokens, token)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tokens: %w", err)
	}

	return tokens, nil
}

func (r *Repository) UpdateTokenState(ctx context.Context, token *model.Honeytoken) error {
	const query = `
UPDATE honeytokens
SET content_hash = ?, updated_at = ?, status = ?, last_check_at = ?, last_known_mtime = ?, last_known_atime = ?, notes = ?
WHERE id = ?
`

	_, err := r.db.ExecContext(
		ctx,
		query,
		token.ContentHash,
		formatTime(token.UpdatedAt),
		token.Status,
		formatTimePtr(token.LastCheckAt),
		formatTimePtr(token.LastKnownMTime),
		formatTimePtr(token.LastKnownATime),
		token.Notes,
		token.ID,
	)
	if err != nil {
		return fmt.Errorf("update token state: %w", err)
	}

	return nil
}

func scanToken(scanner interface {
	Scan(dest ...any) error
}) (model.Honeytoken, error) {
	var (
		token             model.Honeytoken
		createdAtRaw      string
		updatedAtRaw      string
		lastCheckAtRaw    sql.NullString
		lastKnownMTimeRaw sql.NullString
		lastKnownATimeRaw sql.NullString
	)

	err := scanner.Scan(
		&token.ID,
		&token.Type,
		&token.Target,
		&token.Name,
		&token.Path,
		&token.ContentHash,
		&token.Password,
		&token.URL,
		&token.Login,
		&createdAtRaw,
		&updatedAtRaw,
		&token.Status,
		&lastCheckAtRaw,
		&lastKnownMTimeRaw,
		&lastKnownATimeRaw,
		&token.Notes,
	)
	if err != nil {
		return model.Honeytoken{}, fmt.Errorf("scan token: %w", err)
	}

	token.CreatedAt, err = parseTime(createdAtRaw)
	if err != nil {
		return model.Honeytoken{}, err
	}

	token.UpdatedAt, err = parseTime(updatedAtRaw)
	if err != nil {
		return model.Honeytoken{}, err
	}

	if token.LastCheckAt, err = parseTimePtr(lastCheckAtRaw); err != nil {
		return model.Honeytoken{}, err
	}

	if token.LastKnownMTime, err = parseTimePtr(lastKnownMTimeRaw); err != nil {
		return model.Honeytoken{}, err
	}

	if token.LastKnownATime, err = parseTimePtr(lastKnownATimeRaw); err != nil {
		return model.Honeytoken{}, err
	}

	return token, nil
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func formatTimePtr(value *time.Time) any {
	if value == nil {
		return nil
	}

	return value.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time %q: %w", value, err)
	}

	return parsed, nil
}

func parseTimePtr(value sql.NullString) (*time.Time, error) {
	if !value.Valid || value.String == "" {
		return nil, nil
	}

	parsed, err := parseTime(value.String)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
