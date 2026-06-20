package summarizer

import (
	"context"
	"errors"
)

type StubSummarizer struct {
	Threshold int
}

func NewStub(threshold int) *StubSummarizer {
	return &StubSummarizer{Threshold: threshold}
}

func (s *StubSummarizer) Summarize(_ context.Context, text string) (string, error) {
	if s.Threshold <= 0 {
		return "", errors.New("stub summarizer: threshold must be positive")
	}
	runes := []rune(text)
	if len(runes) <= s.Threshold {
		return text, nil
	}
	return string(runes[:s.Threshold]) + "...", nil
}
