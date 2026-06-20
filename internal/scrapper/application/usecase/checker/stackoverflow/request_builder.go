package stackoverflow

import "fmt"

func buildQuestionURL(apiRoot, questionID, apiKey string) string {
	u := fmt.Sprintf("%s/2.3/questions/%s?site=stackoverflow", apiRoot, questionID)
	if apiKey != "" {
		u += "&key=" + apiKey
	}
	return u
}

func buildAnswersURL(apiRoot, questionID, apiKey string) string {
	u := fmt.Sprintf("%s/2.3/questions/%s/answers?site=stackoverflow&filter=withbody&sort=creation&order=desc", apiRoot, questionID)
	if apiKey != "" {
		u += "&key=" + apiKey
	}
	return u
}

func buildCommentsURL(apiRoot, questionID, apiKey string) string {
	u := fmt.Sprintf("%s/2.3/questions/%s/comments?site=stackoverflow&filter=withbody&sort=creation&order=desc", apiRoot, questionID)
	if apiKey != "" {
		u += "&key=" + apiKey
	}
	return u
}
