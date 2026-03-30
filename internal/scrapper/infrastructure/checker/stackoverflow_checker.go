package checker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

var stackoverflowRegexp = regexp.MustCompile(`^https?://stackoverflow\.com/questions/(\d+)`)

type StackOverflowChecker struct {
	httpClient *http.Client
	apiKey     string
	logger     *slog.Logger
}

func NewStackOverflowChecker(apiKey string, logger *slog.Logger) *StackOverflowChecker {
	return &StackOverflowChecker{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		apiKey:     apiKey,
		logger:     logger,
	}
}

func (c *StackOverflowChecker) Supports(url string) bool {
	return stackoverflowRegexp.MatchString(url)
}

func (c *StackOverflowChecker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	questionID, err := parseStackOverflowURL(string(link.URL))
	if err != nil {
		return false, "", err
	}

	answers, err := c.fetchAnswers(ctx, questionID)
	if err != nil {
		return false, "", err
	}

	// Первая проверка — просто запоминаем момент, ничего не уведомляем
	if link.LastChecked.IsZero() {
		link.LastChecked = time.Now()
		link.LastUpdated = time.Now()
		return false, "", nil
	}

	link.LastChecked = time.Now()

	// Ищем ответы, созданные ПОСЛЕ последней проверки
	for _, a := range answers {
		createdAt := time.Unix(a.CreationDate, 0)
		if !createdAt.After(link.LastUpdated) {
			continue
		}

		// Если тегов нет — любой новый ответ считается обновлением
		if len(options.Tags) == 0 {
			link.LastUpdated = time.Now()
			return true, fmt.Sprintf("Новый ответ на вопрос #%s", questionID), nil
		}

		// Если теги есть — ищем хотя бы один тег в теле ответа (без учёта регистра)
		bodyLower := strings.ToLower(a.Body)
		for _, tag := range options.Tags {
			if strings.Contains(bodyLower, strings.ToLower(tag)) {
				link.LastUpdated = time.Now()
				return true, fmt.Sprintf("Новый ответ по теме \"%s\" на вопрос #%s", tag, questionID), nil
			}
		}
	}

	return false, "", nil
}

type stackOverflowAnswer struct {
	AnswerID     int64  `json:"answer_id"`
	CreationDate int64  `json:"creation_date"`
	Body         string `json:"body"`
}

type stackOverflowAnswerResponse struct {
	Items []stackOverflowAnswer `json:"items"`
}

func (c *StackOverflowChecker) fetchAnswers(ctx context.Context, questionID string) ([]stackOverflowAnswer, error) {
	// filter=withbody заставляет API вернуть поле body у каждого ответа
	apiURL := fmt.Sprintf(
		"https://api.stackexchange.com/2.3/questions/%s/answers?site=stackoverflow&filter=withbody&sort=creation&order=desc",
		questionID,
	)
	if c.apiKey != "" {
		apiURL += "&key=" + c.apiKey
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stackoverflow request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stackoverflow API returned status %d", resp.StatusCode)
	}

	var result stackOverflowAnswerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result.Items, nil
}

func parseStackOverflowURL(rawURL string) (string, error) {
	matches := stackoverflowRegexp.FindStringSubmatch(rawURL)
	if len(matches) < 2 {
		return "", fmt.Errorf("cannot parse stackoverflow url: %s", rawURL)
	}
	id := matches[1]
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		return "", fmt.Errorf("invalid question id in url: %s", rawURL)
	}
	return id, nil
}
