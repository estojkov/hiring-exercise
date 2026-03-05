package shortener

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math/big"
	"strings"
)

const (
	collisionsRetries = 5
	shortCodeLength   = 6
)

const (
	encodingSpace = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var (
	ErrShortenerBadRequest = errors.New("bad request")
	ErrShortenerInvalidUrl = errors.New("invalid url")

	ErrRedirectInvalidShortCode = errors.New("invalid short code")
	ErrRedirectCodeNotFound     = errors.New("code not found")
)

type ShorteningRequest struct {
	Url string `json:"url"`
}

type ShorteningResponse struct {
	Code        string `json:"shortCode"`
	ShortUrl    string `json:"shortUrl"`
	OriginalUrl string `json:"originalUrl"`
}

type RedirectResponse struct {
	Url string `json:"url"`
}

type Validator interface {
	ValidateUrl(originalUrl string) error
	ValidateShortCode(code string) error
}

type Repository interface {
	Save(ctx context.Context, code string, url string) (bool, error)
	GetByUrl(ctx context.Context, url string) (*string, bool, error)
	GetByCode(ctx context.Context, code string) (*string, bool, error)
}

type Cache interface {
	Get(ctx context.Context, code string) (*string, bool)
	Set(ctx context.Context, code string, url string)
}

type Shortener struct {
	validator         Validator
	repository        Repository
	cache             Cache
	baseUrl           string
	shortCodeLength   int
	collisionsRetries int
}

func New(validator Validator, repository Repository, cache Cache, baseUrl string) *Shortener {
	return &Shortener{
		validator:         validator,
		repository:        repository,
		cache:             cache,
		baseUrl:           baseUrl,
		shortCodeLength:   shortCodeLength,
		collisionsRetries: collisionsRetries,
	}
}

func (s *Shortener) Shorten(ctx context.Context, body io.Reader) (*ShorteningResponse, error) {
	var request ShorteningRequest
	if err := json.NewDecoder(body).Decode(&request); err != nil {
		log.Printf("error decoding request: %v", err)
		return nil, ErrShortenerBadRequest
	}

	originalUrl := strings.TrimSpace(request.Url)

	if err := s.validator.ValidateUrl(originalUrl); err != nil {
		log.Printf("validation error: %s", err)
		return nil, ErrShortenerInvalidUrl
	}

	code, found, err := s.repository.GetByUrl(ctx, originalUrl)
	if err != nil {
		log.Printf("repository error: %s", err)
		return nil, err
	}

	if found {
		return &ShorteningResponse{
			Code:        *code,
			ShortUrl:    s.baseUrl + "/" + *code,
			OriginalUrl: originalUrl,
		}, nil
	}

	for i := 0; i < s.collisionsRetries; i++ {
		shortCode, err := generateShortCode(s.shortCodeLength)
		if err != nil {
			return nil, err
		}

		inserted, err := s.repository.Save(ctx, *shortCode, originalUrl)
		if err != nil {
			return nil, err
		}

		if inserted {
			return &ShorteningResponse{
				Code:        *shortCode,
				ShortUrl:    s.baseUrl + "/" + *shortCode,
				OriginalUrl: originalUrl,
			}, nil
		}
		log.Printf("collision retry #%d", i)
	}

	return nil, errors.New("could not generate short code")
}

func (s *Shortener) Redirect(ctx context.Context, shortCode string) (*RedirectResponse, error) {
	if err := s.validator.ValidateShortCode(shortCode); err != nil {
		log.Printf("validation error: %s", err)
		return nil, ErrRedirectInvalidShortCode
	}

	if url, ok := s.cache.Get(ctx, shortCode); ok {
		return &RedirectResponse{Url: *url}, nil
	}

	url, found, err := s.repository.GetByCode(ctx, shortCode)
	if err != nil {
		log.Printf("repository error: %s", err)
		return nil, err
	}

	if !found {
		return nil, ErrRedirectCodeNotFound
	}

	s.cache.Set(ctx, shortCode, *url)

	return &RedirectResponse{Url: *url}, nil
}

func generateShortCode(length int) (*string, error) {
	lengthSpace := len(encodingSpace)
	maxNum := big.NewInt(int64(lengthSpace))

	var code strings.Builder
	code.Grow(length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, maxNum)
		if err != nil {
			return nil, err
		}

		letter := encodingSpace[num.Int64()]
		code.WriteByte(letter)
	}

	codeStr := code.String()
	return &codeStr, nil
}
