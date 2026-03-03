package validation

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var ErrBadSchema = errors.New("scheme must be http or https")
var ErrMissingHost = errors.New("missing host")
var ErrEmptyURL = errors.New("empty URL")

type Validator struct {
}

func Url() *Validator {
	return &Validator{}
}

func (v *Validator) Validate(raw string) (*string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrEmptyURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, ErrBadSchema
	}
	if u.Host == "" {
		return nil, ErrMissingHost
	}

	// Normalize host (lower-case) and strip default ports.
	host := strings.ToLower(u.Host)
	h, p, err := net.SplitHostPort(host)
	if err == nil {
		if (u.Scheme == "http" && p == "80") || (u.Scheme == "https" && p == "443") {
			host = h
		}
	}
	u.Host = host

	// Drop fragment (never sent to server anyway).
	u.Fragment = ""

	// Canonical string for hashing.
	canonical := u.String()

	return &canonical, nil
}
