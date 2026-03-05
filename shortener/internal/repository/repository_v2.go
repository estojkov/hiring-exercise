package repository

import (
	"context"
	"database/sql"
	"errors"
)

const (
	insertURLQuery = `
	INSERT INTO short_urls (long_url)
	VALUES ($1)
	ON CONFLICT (long_url) DO NOTHING
	RETURNING id
`
	findByURLWithIDQuery = `
	SELECT id, code
	FROM short_urls
	WHERE long_url = $1
`
	updateCodeQuery = `
	UPDATE short_urls SET code = $1 WHERE id = $2
`
)

// InsertURL inserts a row with only long_url (code is NULL initially).
// Returns (id, existingCode, inserted, err). If the URL already exists,
// inserted is false and existingCode contains the existing code (may be nil if not yet set).
func (r *Repository) InsertURL(ctx context.Context, longURL string) (int64, *string, bool, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, insertURLQuery, longURL).Scan(&id)
	if err == nil {
		return id, nil, true, nil
	}

	// If no rows returned, the ON CONFLICT fired — query existing row
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, nil, false, err
	}

	var existingCode sql.NullString
	err = r.db.QueryRowContext(ctx, findByURLWithIDQuery, longURL).Scan(&id, &existingCode)
	if err != nil {
		return 0, nil, false, err
	}

	var codePtr *string
	if existingCode.Valid {
		codePtr = &existingCode.String
	}
	return id, codePtr, false, nil
}

// UpdateCode sets the short code for a given row ID.
func (r *Repository) UpdateCode(ctx context.Context, id int64, code string) error {
	_, err := r.db.ExecContext(ctx, updateCodeQuery, code, id)
	return err
}
