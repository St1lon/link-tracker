package summarizer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultHTTPClientTimeout = 30 * time.Second

// HuggingFaceSummarizer uses the Hugging Face Inference API to summarize text.
// Model: facebook/bart-large-cnn (or any seq2seq summarization model).
type HuggingFaceSummarizer struct {
	apiURL string
	apiKey string
	client *http.Client
}

// NewHuggingFace creates a summarizer backed by the Hugging Face Inference API.
// apiURL example: "https://api-inference.huggingface.co/models/facebook/bart-large-cnn"
func NewHuggingFace(apiURL, apiKey string) *HuggingFaceSummarizer {
	return &HuggingFaceSummarizer{
		apiURL: apiURL,
		apiKey: apiKey,
		client: &http.Client{Timeout: defaultHTTPClientTimeout},
	}
}

type hfRequest struct {
	Inputs string `json:"inputs"`
}

type hfResponse struct {
	SummaryText string `json:"summary_text"`
}

func (h *HuggingFaceSummarizer) Summarize(ctx context.Context, text string) (string, error) {
	prompt := fmt.Sprintf("Summarize the following update in 2–3 sentences:\n\n%s", text)

	body, err := json.Marshal(hfRequest{Inputs: prompt})
	if err != nil {
		return "", fmt.Errorf("huggingface summarizer: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.apiURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("huggingface summarizer: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if h.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.apiKey)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("huggingface summarizer: http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("huggingface summarizer: read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("huggingface summarizer: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var results []hfResponse
	if unmarshalErr := json.Unmarshal(raw, &results); unmarshalErr != nil || len(results) == 0 {
		return "", fmt.Errorf("huggingface summarizer: decode response: %w", unmarshalErr)
	}

	summary := strings.TrimSpace(results[0].SummaryText)
	if summary == "" {
		return text, nil
	}
	return summary, nil
}
