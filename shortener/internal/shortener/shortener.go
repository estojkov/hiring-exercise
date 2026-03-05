package shortener

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"strings"
)

const encodingSpace = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var ErrInvalidURL = errors.New("invalid URL")

type ShorteningRequest struct {
	URL string `json:"url"`
}

type ShorteningResponse struct {
	ShortCode   string `json:"shortCode"`
	ShortURL    string `json:"shortUrl"`
	OriginalURL string `json:"originalUrl"`
}

type Validator interface {
	Validate(raw string) (*string, error)
}

type Repository interface {
	Save(ctx context.Context, originalUrl string, shortCode string) (bool, error)
	FindByURL(ctx context.Context, longURL string) (*string, bool, error)
}

type Cache interface {
	Set(ctx context.Context, code string, longURL string)
}

type Shortener struct {
	validator        Validator
	repository       Repository
	cache            Cache
	baseUrl          string
	collisionRetries int
	shortCodeLength  int
}

func New(validator Validator, repository Repository, cache Cache, baseUrl string) *Shortener {
	return &Shortener{
		validator:        validator,
		repository:       repository,
		cache:            cache,
		baseUrl:          strings.TrimRight(baseUrl, "/"),
		collisionRetries: 3,
		shortCodeLength:  6,
	}
}

func (s *Shortener) Shorten(ctx context.Context, body io.Reader) (*ShorteningResponse, error) {

	var shorten ShorteningRequest
	if err := json.NewDecoder(body).Decode(&shorten); err != nil {
		return nil, err
	}
	originalUrl := shorten.URL

	longURL, err := s.validator.Validate(originalUrl)
	if err != nil {
		return nil, errors.Join(ErrInvalidURL, err)
	}

	// Check if this URL was already shortened
	code, found, err := s.repository.FindByURL(ctx, *longURL)
	if err != nil {
		return nil, err
	}
	if found {
		return &ShorteningResponse{
			ShortCode:   *code,
			ShortURL:    s.baseUrl + "/" + *code,
			OriginalURL: *longURL,
		}, nil
	}

	for i := 0; i < s.collisionRetries; i++ {
		shortCode, err := generateShortCode(s.shortCodeLength)
		if err != nil {
			return nil, err
		}

		inserted, err := s.repository.Save(ctx, *longURL, shortCode)
		if err != nil {
			return nil, err
		}

		if !inserted {
			// ON CONFLICT on long_url fired — another request inserted this URL
			// concurrently. Re-query to get the existing code.
			code, found, err := s.repository.FindByURL(ctx, *longURL)
			if err != nil {
				return nil, err
			}
			if found {
				return &ShorteningResponse{
					ShortCode:   *code,
					ShortURL:    s.baseUrl + "/" + *code,
					OriginalURL: *longURL,
				}, nil
			}
			return nil, errors.New("unexpected state: URL not found after conflict")
		}

		// Write-through cache
		if s.cache != nil {
			s.cache.Set(ctx, shortCode, *longURL)
		}

		return &ShorteningResponse{
			ShortCode:   shortCode,
			ShortURL:    s.baseUrl + "/" + shortCode,
			OriginalURL: *longURL,
		}, nil
	}

	return nil, errors.New("max retries exceeded")
}

func generateShortCode(length int) (string, error) {
	max := big.NewInt(int64(len(encodingSpace)))
	var code strings.Builder
	code.Grow(length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		code.WriteByte(encodingSpace[n.Int64()])
	}
	return code.String(), nil
}
