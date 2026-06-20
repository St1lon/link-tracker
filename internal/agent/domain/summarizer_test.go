package domain

import (
	"context"
	"testing"
)

type stubSummarizer struct{ called bool }

func (s *stubSummarizer) Summarize(_ context.Context, _ string) (string, error) {
	s.called = true
	return "summarized", nil
}

func TestMaybeSummarize_LongText(t *testing.T) {
	cfg := SummarizationConfig{Threshold: 10}
	s := &stubSummarizer{}
	text := "this is a much longer text that exceeds the threshold"
	result, err := MaybeSummarize(context.Background(), text, cfg, s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !s.called {
		t.Error("expected summarizer to be called for long text")
	}
	if result == text {
		t.Error("expected summarized result, got original text")
	}
}

func TestMaybeSummarize_ShortText(t *testing.T) {
	cfg := SummarizationConfig{Threshold: 100}
	s := &stubSummarizer{}
	text := "short"
	result, err := MaybeSummarize(context.Background(), text, cfg, s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.called {
		t.Error("expected summarizer NOT to be called for short text")
	}
	if result != text {
		t.Errorf("expected original text, got %q", result)
	}
}
