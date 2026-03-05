package shortener

import (
	"context"
	"encoding/json"
	"errors"
	"io"
)

// RepositoryV2 extends the base Repository with methods needed for the v2 flow.
type RepositoryV2 interface {
	Repository
	InsertURL(ctx context.Context, longURL string) (id int64, existingCode *string, inserted bool, err error)
	UpdateCode(ctx context.Context, id int64, code string) error
}

func base62Encode(num int64) string {
	if num == 0 {
		return string(encodingSpace[0])
	}
	base := int64(len(encodingSpace))
	var digits []byte
	for num > 0 {
		digits = append(digits, encodingSpace[num%base])
		num /= base
	}
	// Reverse
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

// ShortenV2 generates a short code deterministically from the database row ID (base62-encoded).
func (s *Shortener) ShortenV2(ctx context.Context, body io.Reader) (*ShorteningResponse, error) {
	var req ShorteningRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return nil, err
	}

	longURL, err := s.validator.Validate(req.URL)
	if err != nil {
		return nil, errors.Join(ErrInvalidURL, err)
	}

	repoV2, ok := s.repository.(RepositoryV2)
	if !ok {
		return nil, errors.New("repository does not support v2 operations")
	}

	id, existingCode, inserted, err := repoV2.InsertURL(ctx, *longURL)
	if err != nil {
		return nil, err
	}

	if !inserted {
		// URL already exists
		if existingCode != nil {
			return &ShorteningResponse{
				ShortCode:   *existingCode,
				ShortURL:    s.baseUrl + "/" + *existingCode,
				OriginalURL: *longURL,
			}, nil
		}
		// Row exists but code not yet set — encode from ID
	}

	code := base62Encode(id)

	if err := repoV2.UpdateCode(ctx, id, code); err != nil {
		return nil, err
	}

	if s.cache != nil {
		s.cache.Set(ctx, code, *longURL)
	}

	return &ShorteningResponse{
		ShortCode:   code,
		ShortURL:    s.baseUrl + "/" + code,
		OriginalURL: *longURL,
	}, nil
}
