package validations

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

type Validator struct {
}

func New() *Validator {
	return &Validator{}
}

func isPrivateIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}

func (v *Validator) Validate(raw string) (*string, error) {

	longUrl := strings.TrimSpace(raw)

	if longUrl == "" {
		return nil, errors.New("empty url")
	}

	url, err := url.Parse(longUrl)
	if err != nil {
		return nil, err
	}

	if url.Scheme != "http" && url.Scheme != "https" {
		return nil, errors.New("invalid url scheme")
	}

	if url.Host == "" {
		return nil, errors.New("invalid url host")
	}

	host := strings.ToLower(url.Host)
	h, p, err := net.SplitHostPort(host)
	if err == nil {
		if (url.Scheme == "http" && p == "80") || (url.Scheme == "https" && p == "443") {
			host = h
		}
	}
	hostname := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostname = h
	}
	ips, err2 := net.LookupIP(hostname)
	if err2 != nil {
		return nil, errors.New("unable to resolve host")
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return nil, errors.New("URLs pointing to private/internal addresses are not allowed")
		}
	}

	url.Host = host

	url.Fragment = ""

	res := url.String()
	return &res, nil
}
