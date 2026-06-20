package kafka

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONEventCodec_DecodeProcessedUpdate(t *testing.T) {
	codec := NewJSONEventCodec()

	update, err := codec.DecodeLinkUpdate(context.Background(), []byte(`{
		"id": 123,
		"url": "https://example.com",
		"description": "1. critical update",
		"tgChatIds": [111],
		"priority": "HIGH"
	}`))

	require.NoError(t, err)
	assert.Equal(t, int64(123), update.ID)
	assert.Equal(t, "https://example.com", update.URL)
	assert.Equal(t, []int64{111}, update.TgChatIDs)
	require.NotNil(t, update.Description)
	assert.Equal(t, "1. critical update", *update.Description)
}
