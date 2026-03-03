package repository

import (
	"context"
	"database/sql"
	"errors"
)

const (
	saveShortURLQuery = `
	INSERT INTO short_urls (code, long_url, url_hash)
	VALUES ($1, $2, $3)
`
	getShortURLQuery = `
	SELECT long_url
	FROM short_urls
	WHERE code = $1
`
	findByHashQuery = `
	SELECT code
	FROM short_urls
	WHERE url_hash = $1
`
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Save(ctx context.Context, shortCode, longURL string, urlHash []byte) error {
	_, err := r.db.ExecContext(ctx, saveShortURLQuery, shortCode, longURL, urlHash)
	return err
}

func (r *Repo) Get(ctx context.Context, shortCode string) (*string, error) {
	var longURL string

	err := r.db.QueryRowContext(ctx, getShortURLQuery, shortCode).Scan(&longURL)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &longURL, nil
}

func (r *Repo) FindByHash(ctx context.Context, urlHash []byte) (*string, bool, error) {
	var code string
	err := r.db.QueryRowContext(ctx, findByHashQuery, urlHash).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &code, true, nil
}
