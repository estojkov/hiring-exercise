package shortener

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

const ttl = 24 * time.Hour / time.Second // 24 hours in seconds

const (
	shortenerCodeRetries = 5
	shortenerCodeLength  = 6
)

var (
	ErrInvalidURL                    = errors.New("invalid URL")
	ErrCodeGeneration                = errors.New("failed to generate unique short code")
	ErrCodeSave                      = errors.New("failed to save short URL")
	ErrCodeGenerationRetriesExceeded = errors.New("exceeded short code generation retry limit")
	ErrCodeNotFound                  = errors.New("short code not found")
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortCode   string `json:"shortCode"`
	ShortURL    string `json:"shortUrl"`
	OriginalUrl string `json:"originalUrl"`
}

type Validator interface {
	Validate(url string) (*string, error)
}

type Repository interface {
	Save(ctx context.Context, shortCode, longURL string, urlHash []byte) error
	Get(ctx context.Context, shortCode string) (*string, error)
	FindByHash(ctx context.Context, urlHash []byte) (*string, bool, error)
}

type Service struct {
	validator        Validator
	repository       Repository
	baseUrl          string
	shortCodeLength  int
	shortCodeRetries int
}

type Option func(*Service)

func WithShortCodeLength(length int) Option {
	return func(s *Service) {
		s.shortCodeLength = length
	}
}

func WithShortCodeRetries(retries int) Option {
	return func(s *Service) {
		s.shortCodeRetries = retries
	}
}

func New(validator Validator, repository Repository, baseUrl string, opts ...Option) *Service {
	svc := &Service{
		validator:        validator,
		repository:       repository,
		baseUrl:          strings.TrimRight(baseUrl, "/"),
		shortCodeLength:  shortenerCodeLength,
		shortCodeRetries: shortenerCodeRetries,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

func (s *Service) Shorten(ctx context.Context, body io.Reader) (*ShortenResponse, error) {
	var shorten ShortenRequest
	if err := json.NewDecoder(body).Decode(&shorten); err != nil {
		return nil, err
	}
	originalUrl := shorten.URL

	longURL, err := s.validator.Validate(originalUrl)
	if err != nil {
		return nil, errors.Join(ErrInvalidURL, err)
	}

	//expiresAt := time.Now().UTC().Add(ttl * time.Second)

	urlHash := sha256.Sum256([]byte(*longURL))

	code, found, err := s.repository.FindByHash(ctx, urlHash[:])
	if err != nil {
		return nil, err
	}
	if found {
		return &ShortenResponse{
			ShortCode:   *code,
			ShortURL:    strings.Join([]string{s.baseUrl, *code}, "/"),
			OriginalUrl: *longURL,
		}, nil
	}

	// Generate random code with retry on collision.
	for i := 0; i < s.shortCodeRetries; i++ {
		code, err := randomCode(s.shortCodeLength)
		if err != nil {
			return nil, errors.Join(ErrCodeGeneration, err)
		}

		err = s.repository.Save(ctx, code, *longURL, urlHash[:])
		if err != nil && isUniqueViolation(err) {
			// collision or hash conflict; retry (if hash unique index exists, collision is on hash)
			continue
		}
		if err != nil {
			return nil, errors.Join(ErrCodeSave, err)
		}

		return &ShortenResponse{
			ShortCode:   code,
			ShortURL:    strings.Join([]string{s.baseUrl, code}, "/"),
			OriginalUrl: *longURL,
		}, nil
	}

	return nil, ErrCodeGenerationRetriesExceeded
}

func isUniqueViolation(err error) bool {
	errMsg := err.Error()
	return strings.Contains(errMsg, "unique constraint") ||
		strings.Contains(errMsg, "duplicate key")
}

func (s *Service) Resolve(ctx context.Context, shortCode string) (*string, error) {
	longURL, err := s.repository.Get(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if longURL == nil {
		return nil, ErrCodeNotFound
	}
	return longURL, nil
}

func isValidCode(code string) bool {
	if len(code) < 3 || len(code) > 32 {
		return false
	}
	for _, r := range code {
		if !(r >= '0' && r <= '9') &&
			!(r >= 'A' && r <= 'Z') &&
			!(r >= 'a' && r <= 'z') &&
			r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func randomCode(length int) (string, error) {
	// Use crypto/rand for strong randomness.
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.Grow(length)
	for i := 0; i < length; i++ {
		sb.WriteByte(alphabet[int(b[i])%len(alphabet)])
	}
	return sb.String(), nil
}
