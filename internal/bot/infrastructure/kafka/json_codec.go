package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

var errCheckFailuresNotSupported = errors.New("json codec: check failures not supported on processed-updates topic")

type processedUpdate struct {
	ID          int64   `json:"id"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	TgChatIDs   []int64 `json:"tgChatIds"`
	Priority    string  `json:"priority"`
}

type JSONEventCodec struct{}

func NewJSONEventCodec() *JSONEventCodec { return &JSONEventCodec{} }

func (c *JSONEventCodec) DecodeLinkUpdate(_ context.Context, data []byte) (botapi.LinkUpdate, error) {
	var pu processedUpdate
	if err := json.Unmarshal(data, &pu); err != nil {
		return botapi.LinkUpdate{}, fmt.Errorf("json codec: decode processed update: %w", err)
	}
	desc := pu.Description
	return botapi.LinkUpdate{
		ID:          pu.ID,
		URL:         pu.URL,
		Description: &desc,
		TgChatIDs:   pu.TgChatIDs,
	}, nil
}

func (c *JSONEventCodec) DecodeCheckFailures(_ context.Context, _ []byte) (botapi.CheckFailuresReport, error) {
	return botapi.CheckFailuresReport{}, errCheckFailuresNotSupported
}
