package validations

import (
	"errors"
	"net/url"
	"strings"
)

type ShortenerValidator struct {
}

func New() *ShortenerValidator {
	return &ShortenerValidator{}
}

// check list:
//1. url is empty
//2. allowed scheme - http, https

func (s *ShortenerValidator) ValidateUrl(originalUrl string) error {
	if originalUrl == "" {
		return errors.New("empty url")
	}

	url, err := url.Parse(originalUrl)
	if err != nil {
		return err
	}

	scheme := strings.ToLower(url.Scheme)

	if !(scheme == "http" || scheme == "https") {
		return errors.New("invalid scheme")
	}

	return nil

}

// check list
// 1. empty
// 2. each symbol is part of encodingSpace
// 3. length
func (s *ShortenerValidator) ValidateShortCode(code string) error {
	if code == "" {
		return errors.New("empty code")
	}

	return nil
}
