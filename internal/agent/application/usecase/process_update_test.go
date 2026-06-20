package usecase

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type fakePublisher struct {
	mu        sync.Mutex
	published []domain.ProcessedUpdate
	err       error
}

func (f *fakePublisher) Publish(_ context.Context, u domain.ProcessedUpdate) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.published = append(f.published, u)
	return nil
}

func (f *fakePublisher) Published() []domain.ProcessedUpdate {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]domain.ProcessedUpdate(nil), f.published...)
}

type fakeSummarizer struct {
	called bool
	result string
}

func (f *fakeSummarizer) Summarize(_ context.Context, text string) (string, error) {
	f.called = true
	if f.result != "" {
		return f.result, nil
	}
	return text[:10] + "...", nil
}

func defaultFilterCfg() domain.FilterConfig {
	return domain.FilterConfig{
		StopWords:       []string{"spam"},
		ExcludedAuthors: []string{"bot-user"},
		MinLength:       10,
	}
}

func defaultSumCfg(threshold int) domain.SummarizationConfig {
	return domain.SummarizationConfig{Threshold: threshold}
}

func defaultPriorityCfg() domain.PrioritizationConfig {
	return domain.PrioritizationConfig{
		HighKeywords: []string{"critical", "urgent", "breaking", "security"},
		LowKeywords:  []string{"minor", "typo", "chore", "docs"},
	}
}

func defaultGroupingCfg(window time.Duration) domain.GroupingConfig {
	return domain.GroupingConfig{Window: window}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestUseCase(pub *fakePublisher, sum *fakeSummarizer, threshold int, window time.Duration) *ProcessUpdateUseCase {
	return New(
		defaultFilterCfg(),
		defaultSumCfg(threshold),
		defaultGroupingCfg(window),
		sum,
		domain.NewKeywordPrioritizer(defaultPriorityCfg()),
		pub,
		discardLogger(),
	)
}

func TestProcessUpdate_FilteredByStopWord(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          1,
		Description: "this is spam content here",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	assert.Empty(t, pub.Published())
}

func TestProcessUpdate_FilteredByAuthor(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          2,
		Description: "valid long enough content",
		Author:      "bot-user",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	assert.Empty(t, pub.Published())
}

func TestProcessUpdate_FilteredByMinLength(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          3,
		Description: "short",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	assert.Empty(t, pub.Published())
}

func TestProcessUpdate_PassesAndPublishes(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	update := domain.RawUpdate{
		ID:          4,
		URL:         "https://example.com/1",
		Description: "this is a perfectly valid update message",
		Author:      "alice",
		TgChatIDs:   []int64{1, 2},
	}

	require.NoError(t, uc.Process(context.Background(), update))
	require.Len(t, pub.Published(), 1)
	assert.Equal(t, int64(4), pub.Published()[0].ID)
}

func TestProcessUpdate_SummarizesLongText(t *testing.T) {
	pub := &fakePublisher{}
	sum := &fakeSummarizer{result: "short summary"}
	uc := newTestUseCase(pub, sum, 20, 0)

	update := domain.RawUpdate{
		ID:          5,
		URL:         "https://example.com/2",
		Description: "this is a very long update description that exceeds the threshold value",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	}

	require.NoError(t, uc.Process(context.Background(), update))
	assert.True(t, sum.called)
	require.Len(t, pub.Published(), 1)
	assert.Equal(t, "short summary", pub.Published()[0].Description)
}

func TestProcessUpdate_PublisherError(t *testing.T) {
	pub := &fakePublisher{err: errors.New("kafka down")}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	update := domain.RawUpdate{
		ID:          6,
		URL:         "https://example.com/3",
		Description: "valid message that should be published",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	}

	err := uc.Process(context.Background(), update)
	require.Error(t, err)
}

func TestProcessUpdate_PriorityHigh(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          7,
		URL:         "https://example.com/high",
		Description: "critical bug fix in authorization flow",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	require.Len(t, pub.Published(), 1)
	assert.Equal(t, domain.PriorityHigh, pub.Published()[0].Priority)
}

func TestProcessUpdate_PriorityMedium(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          8,
		URL:         "https://example.com/medium",
		Description: "regular update in link tracking workflow",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	require.Len(t, pub.Published(), 1)
	assert.Equal(t, domain.PriorityMedium, pub.Published()[0].Priority)
}

func TestProcessUpdate_PriorityLow(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, 0)

	err := uc.Process(context.Background(), domain.RawUpdate{
		ID:          9,
		URL:         "https://example.com/low",
		Description: "fix typo in readme file",
		Author:      "alice",
		TgChatIDs:   []int64{1},
	})

	require.NoError(t, err)
	require.Len(t, pub.Published(), 1)
	assert.Equal(t, domain.PriorityLow, pub.Published()[0].Priority)
}

func TestProcessUpdate_GroupsMultipleUpdates(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, time.Minute)

	require.NoError(t, uc.Process(context.Background(), domain.RawUpdate{
		ID:          10,
		URL:         "https://example.com/a",
		Description: "minor documentation update",
		Author:      "alice",
		TgChatIDs:   []int64{100},
	}))
	require.NoError(t, uc.Process(context.Background(), domain.RawUpdate{
		ID:          11,
		URL:         "https://example.com/b",
		Description: "urgent security patch released",
		Author:      "bob",
		TgChatIDs:   []int64{100},
	}))

	require.NoError(t, uc.Flush())
	published := pub.Published()
	require.Len(t, published, 1)
	assert.Equal(t, []int64{100}, published[0].TgChatIDs)
	assert.Equal(t, domain.PriorityHigh, published[0].Priority)
	assert.Equal(t, "1. minor documentation update (https://example.com/a)\n2. urgent security patch released (https://example.com/b)", published[0].Description)
}

func TestProcessUpdate_SingleUpdateWithoutGrouping(t *testing.T) {
	pub := &fakePublisher{}
	uc := newTestUseCase(pub, &fakeSummarizer{}, 500, time.Minute)

	require.NoError(t, uc.Process(context.Background(), domain.RawUpdate{
		ID:          12,
		URL:         "https://example.com/single",
		Description: "regular update without related events",
		Author:      "alice",
		TgChatIDs:   []int64{200},
	}))

	require.NoError(t, uc.Flush())
	published := pub.Published()
	require.Len(t, published, 1)
	assert.Equal(t, int64(12), published[0].ID)
	assert.Equal(t, "regular update without related events", published[0].Description)
	assert.Equal(t, []int64{200}, published[0].TgChatIDs)
	assert.Equal(t, domain.PriorityMedium, published[0].Priority)
}
