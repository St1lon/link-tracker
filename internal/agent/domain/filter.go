package domain

import "strings"

type FilterConfig struct {
	StopWords       []string
	ExcludedAuthors []string
	MinLength       int
}

func Filter(update RawUpdate, cfg FilterConfig) bool {
	if len([]rune(update.Description)) < cfg.MinLength {
		return false
	}

	descLower := strings.ToLower(update.Description)
	for _, word := range cfg.StopWords {
		if strings.Contains(descLower, strings.ToLower(word)) {
			return false
		}
	}

	authorLower := strings.ToLower(update.Author)
	for _, excluded := range cfg.ExcludedAuthors {
		if strings.EqualFold(authorLower, strings.ToLower(excluded)) {
			return false
		}
	}

	return true
}
