package stackoverflow

import (
	"context"
	"fmt"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

type httpFetcher struct {
	doer    HTTPDoer
	apiKey  string
	apiRoot string
}

func newHTTPFetcher(doer HTTPDoer, apiKey, apiRoot string) *httpFetcher {
	if doer == nil {
		doer = &http.Client{Timeout: defaultHTTPClientTimeout}
	}
	return &httpFetcher{doer: doer, apiKey: apiKey, apiRoot: apiRoot}
}

func (f *httpFetcher) FetchQuestionTitle(ctx context.Context, questionID string) (string, error) {
	req, err := makeStackOverflowRequest(ctx, buildQuestionURL(f.apiRoot, questionID, f.apiKey))
	if err != nil {
		return "", err
	}
	resp, err := sharedhttp.Do(f.doer, req, "stackoverflow")
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	result, err := decodeStackOverflowResponse[QuestionResponse](resp)
	if err != nil {
		return "", err
	}
	if len(result.Items) == 0 {
		return "", fmt.Errorf("question %s not found", questionID)
	}
	return result.Items[0].Title, nil
}

func (f *httpFetcher) FetchAnswers(ctx context.Context, questionID string) ([]Answer, error) {
	req, err := makeStackOverflowRequest(ctx, buildAnswersURL(f.apiRoot, questionID, f.apiKey))
	if err != nil {
		return nil, err
	}
	resp, err := sharedhttp.Do(f.doer, req, "stackoverflow")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	result, err := decodeStackOverflowResponse[AnswerResponse](resp)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (f *httpFetcher) FetchComments(ctx context.Context, questionID string) ([]Comment, error) {
	req, err := makeStackOverflowRequest(ctx, buildCommentsURL(f.apiRoot, questionID, f.apiKey))
	if err != nil {
		return nil, err
	}
	resp, err := sharedhttp.Do(f.doer, req, "stackoverflow")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	result, err := decodeStackOverflowResponse[CommentResponse](resp)
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}
