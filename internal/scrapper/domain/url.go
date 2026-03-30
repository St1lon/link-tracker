package domain

import (
	"fmt"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
	"net/url"
	"strings"
)

type URL string

func NewURL(rawURL string) (URL, error) {
	rawURL = strings.TrimSpace(rawURL)

	if rawURL == "" {
		return "", pkgerrors.New("NewURL", "url cannot be empty")
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", pkgerrors.New("NewURL", fmt.Sprintf("invalid url format: %v", err))
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", pkgerrors.New("NewURL", "url must start with http:// or https://")
	}

	if parsedURL.Host == "" {
		return "", pkgerrors.New("NewURL", "url must have a host")
	}

	host := strings.ToLower(parsedURL.Hostname())
	if !isAllowedHost(host) {
		return "", pkgerrors.New("NewURL", "unsupported domain: only github.com and stackoverflow.com are allowed")
	}

	return URL(rawURL), nil
}

func (u URL) String() string {
	return string(u)
}

func (u URL) IsGitHub() bool {
	parsed, err := url.Parse(string(u))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "github.com" || strings.HasSuffix(host, ".github.com")
}

func (u URL) IsStackOverflow() bool {
	parsed, err := url.Parse(string(u))
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "stackoverflow.com" || strings.HasSuffix(host, ".stackoverflow.com") ||
		host == "stackexchange.com" || strings.HasSuffix(host, ".stackexchange.com")
}

func isAllowedHost(host string) bool {
	return host == "github.com" || strings.HasSuffix(host, ".github.com") ||
		host == "stackoverflow.com" || strings.HasSuffix(host, ".stackoverflow.com") ||
		host == "stackexchange.com" || strings.HasSuffix(host, ".stackexchange.com")
}
