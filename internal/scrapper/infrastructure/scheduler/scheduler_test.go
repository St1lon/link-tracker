package scheduler

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type stubRepo struct {
	links []*domain.Link
}

func (s *stubRepo) Add(chatID domain.ChatId, link *domain.Link, sub *domain.Subscription) error {
	return nil
}
func (s *stubRepo) Remove(chatID domain.ChatId, link *domain.Link) error { return nil }
func (s *stubRepo) GetByChatID(chatID domain.ChatId) []*domain.TrackedLink { return nil }
func (s *stubRepo) GetByOptions(chatID domain.ChatId, tag string) []*domain.TrackedLink { return nil }
func (s *stubRepo) GetAll() []*domain.Link { return s.links }
func (s *stubRepo) GetSubscribers(url domain.URL) []domain.ChatId { return []domain.ChatId{1} }
func (s *stubRepo) GetCheckOptions(url domain.URL) domain.CheckOptions { return domain.CheckOptions{} }

type stubBot struct{}

func (s *stubBot) SendUpdate(update botapi.LinkUpdate) error { return nil }

type countingChecker struct {
	sleep      time.Duration

	active int32
	max    int32
	calls  int32

	blockCh <-chan struct{}
}

func (c *countingChecker) Supports(url string) bool {
	return true
}

func (c *countingChecker) CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
	atomic.AddInt32(&c.calls, 1)
	cur := atomic.AddInt32(&c.active, 1)
	for {
		max := atomic.LoadInt32(&c.max)
		if cur <= max {
			break
		}
		if atomic.CompareAndSwapInt32(&c.max, max, cur) {
			break
		}
	}

	if c.blockCh != nil {
		<-c.blockCh
	} else {
		time.Sleep(c.sleep)
	}

	atomic.AddInt32(&c.active, -1)
	return false, "", nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestLinkScheduler_CheckAll_ParallelChecks(t *testing.T) {
	t.Parallel()

	links := []*domain.Link{
		{URL: "https://example.com/1"},
		{URL: "https://example.com/2"},
		{URL: "https://example.com/3"},
		{URL: "https://example.com/4"},
	}

	repo := &stubRepo{links: links}
	checker := &countingChecker{sleep: 50 * time.Millisecond}

	s := &LinkScheduler{
		repLinks:   repo,
		botClient:  &stubBot{},
		checkers:   []LinkChecker{checker},
		logger:     testLogger(),
	}
	s.checkAll()

	require.Equal(t, int32(4), atomic.LoadInt32(&checker.calls))
	assert.GreaterOrEqual(t, atomic.LoadInt32(&checker.max), int32(2))
}

func TestLinkScheduler_CheckAll_NoOverlappingRuns(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	checker := &countingChecker{blockCh: release}
	repo := &stubRepo{links: []*domain.Link{{URL: "https://example.com/1"}}}

	s := &LinkScheduler{
		repLinks:   repo,
		botClient:  &stubBot{},
		checkers:   []LinkChecker{checker},
		logger:     testLogger(),
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.checkAll()
	}()

	time.Sleep(30 * time.Millisecond)
	s.checkAll()

	assert.Equal(t, int32(1), atomic.LoadInt32(&checker.calls))
	close(release)
	wg.Wait()
}
