package stackoverflow

import (
	"fmt"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/checker/sharedhttp"
)

func decodeStackOverflowResponse[T any](resp *http.Response) (T, error) {
	var zero T

	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("stackoverflow API returned status %d", resp.StatusCode)
	}

	return sharedhttp.DecodeJSON[T](resp)
}
