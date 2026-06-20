package domain

import "context"

type Summarizer interface {
	Summarize(ctx context.Context, text string) (string, error)
}

type SummarizationConfig struct {
	Threshold int
}

func MaybeSummarize(ctx context.Context, text string, cfg SummarizationConfig, s Summarizer) (string, error) {
	if len([]rune(text)) <= cfg.Threshold {
		return text, nil
	}
	return s.Summarize(ctx, text)
}
