package redirect

import (
	"context"
	"errors"
)

var ErrCodeNotFound = errors.New("short code not found")

type Repository interface {
	FindByCode(ctx context.Context, code string) (*string, bool, error)
}

type Cache interface {
	Get(ctx context.Context, code string) (string, bool)
	Set(ctx context.Context, code string, longURL string)
}

type Redirector struct {
	repository Repository
	cache      Cache
}

func New(repository Repository, cache Cache) *Redirector {
	return &Redirector{repository: repository, cache: cache}
}

func (r *Redirector) Resolve(ctx context.Context, shortCode string) (*string, error) {
	// Check cache first
	if r.cache != nil {
		if longURL, ok := r.cache.Get(ctx, shortCode); ok {
			return &longURL, nil
		}
	}

	longUrl, found, err := r.repository.FindByCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrCodeNotFound
	}

	// Populate cache on miss
	if r.cache != nil {
		r.cache.Set(ctx, shortCode, *longUrl)
	}

	return longUrl, nil
}
