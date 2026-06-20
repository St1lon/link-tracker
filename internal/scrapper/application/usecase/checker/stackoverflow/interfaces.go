package stackoverflow

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

type Fetcher interface {
	FetchQuestionTitle(ctx context.Context, questionID string) (string, error)
	FetchAnswers(ctx context.Context, questionID string) ([]Answer, error)
	FetchComments(ctx context.Context, questionID string) ([]Comment, error)
}

type HTTPDoer = sharedhttp.Doer
