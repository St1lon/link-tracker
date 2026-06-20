package domain

import "testing"

func TestFilter_StopWord(t *testing.T) {
	cfg := FilterConfig{
		StopWords: []string{"spam", "ads"},
		MinLength: 5,
	}
	update := RawUpdate{Description: "this is a spam message", Author: "user1", TgChatIDs: []int64{1}}
	if Filter(update, cfg) {
		t.Error("expected update with stop-word to be filtered out")
	}
}

func TestFilter_StopWordCaseInsensitive(t *testing.T) {
	cfg := FilterConfig{
		StopWords: []string{"spam"},
		MinLength: 5,
	}
	update := RawUpdate{Description: "This contains SPAM content", Author: "user1", TgChatIDs: []int64{1}}
	if Filter(update, cfg) {
		t.Error("expected case-insensitive stop-word match to filter out update")
	}
}

func TestFilter_ExcludedAuthor(t *testing.T) {
	cfg := FilterConfig{
		ExcludedAuthors: []string{"bot-user"},
		MinLength:       5,
	}
	update := RawUpdate{Description: "valid content here", Author: "bot-user", TgChatIDs: []int64{1}}
	if Filter(update, cfg) {
		t.Error("expected update from excluded author to be filtered out")
	}
}

func TestFilter_ExcludedAuthorCaseInsensitive(t *testing.T) {
	cfg := FilterConfig{
		ExcludedAuthors: []string{"Bot-User"},
		MinLength:       5,
	}
	update := RawUpdate{Description: "valid content here", Author: "bot-user", TgChatIDs: []int64{1}}
	if Filter(update, cfg) {
		t.Error("expected case-insensitive author match to filter out update")
	}
}

func TestFilter_MinLength(t *testing.T) {
	cfg := FilterConfig{
		MinLength: 20,
	}
	update := RawUpdate{Description: "short", Author: "user1", TgChatIDs: []int64{1}}
	if Filter(update, cfg) {
		t.Error("expected update below min-length to be filtered out")
	}
}

func TestFilter_ValidUpdate(t *testing.T) {
	cfg := FilterConfig{
		StopWords:       []string{"spam"},
		ExcludedAuthors: []string{"bot-user"},
		MinLength:       10,
	}
	update := RawUpdate{Description: "this is a valid update message", Author: "alice", TgChatIDs: []int64{1}}
	if !Filter(update, cfg) {
		t.Error("expected valid update to pass filtering")
	}
}
