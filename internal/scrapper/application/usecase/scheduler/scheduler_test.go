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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	appmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port/mocks"
	checkermocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/scheduler/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	domainmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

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

	repo := domainmocks.NewLinkRepository(t)
	repo.EXPECT().On("GetAllPaginated", mock.Anything, 100, 0).Return(links, nil).Once()
	repo.EXPECT().On("GetAllPaginated", mock.Anything, 100, len(links)).Return([]*domain.Link{}, nil).Once()
	repo.EXPECT().On("GetSubscribersWithOptions", mock.Anything, mock.Anything).
		Return([]domain.SubscriberWithOptions{{ChatID: 1, Options: domain.CheckOptions{}}}, nil).
		Times(len(links))
	repo.EXPECT().On("SaveLinkState", mock.Anything, mock.Anything).Return(nil).Times(len(links))

	checker := checkermocks.NewLinkChecker(t)
	checker.On("Supports", mock.Anything).Return(true).Times(len(links))

	var active int32
	var maxActive int32
	var calls int32
	checker.On("CheckUpdate", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			atomic.AddInt32(&calls, 1)
			cur := atomic.AddInt32(&active, 1)
			for {
				seen := atomic.LoadInt32(&maxActive)
				if cur <= seen {
					break
				}
				if atomic.CompareAndSwapInt32(&maxActive, seen, cur) {
					break
				}
			}

			link := args.Get(1).(*domain.Link)
			now := time.Now()
			link.LastChecked = now
			if link.LastUpdated.IsZero() {
				link.LastUpdated = now
			}

			time.Sleep(50 * time.Millisecond)
			atomic.AddInt32(&active, -1)
		}).
		Return(false, "", nil).
		Times(len(links))

	bot := appmocks.NewBotNotifier(t)

	s := &LinkScheduler{
		repLinks:  repo,
		botClient: bot,
		checkers:  []LinkChecker{checker},
		logger:    testLogger(),
		pageSize:  100,
		workers:   10,
		megaBatch: 1000,
	}
	s.CheckAll()

	require.Equal(t, int32(4), atomic.LoadInt32(&calls))
	assert.GreaterOrEqual(t, atomic.LoadInt32(&maxActive), int32(2))
}

func TestLinkScheduler_CheckAll_NoOverlappingRuns(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})
	repo := domainmocks.NewLinkRepository(t)
	repo.EXPECT().On("GetAllPaginated", mock.Anything, 100, 0).
		Return([]*domain.Link{{URL: "https://example.com/1"}}, nil).Once()
	repo.EXPECT().On("GetAllPaginated", mock.Anything, 100, 1).Return([]*domain.Link{}, nil).Once()
	repo.EXPECT().On("GetSubscribersWithOptions", mock.Anything, mock.Anything).
		Return([]domain.SubscriberWithOptions{{ChatID: 1, Options: domain.CheckOptions{}}}, nil).Once()
	repo.EXPECT().On("SaveLinkState", mock.Anything, mock.Anything).Return(nil).Once()

	checker := checkermocks.NewLinkChecker(t)
	checker.On("Supports", mock.Anything).Return(true).Once()
	var calls int32
	checker.On("CheckUpdate", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			atomic.AddInt32(&calls, 1)
			select {
			case <-started:
			default:
				close(started)
			}
			link := args.Get(1).(*domain.Link)
			now := time.Now()
			link.LastChecked = now
			if link.LastUpdated.IsZero() {
				link.LastUpdated = now
			}
			<-release
		}).
		Return(false, "", nil).
		Once()

	bot := appmocks.NewBotNotifier(t)

	s := &LinkScheduler{
		repLinks:  repo,
		botClient: bot,
		checkers:  []LinkChecker{checker},
		logger:    testLogger(),
		pageSize:  100,
		workers:   10,
		megaBatch: 1000,
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.CheckAll()
	}()

	select {
	case <-started:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("first scheduler run did not start in time")
	}
	s.CheckAll()

	assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	close(release)
	wg.Wait()
}

func TestLinkScheduler_CheckLink_GroupsSubscribersByPerChatOptions(t *testing.T) {
	t.Parallel()

	url := domain.URL("https://github.com/org/repo")
	repo := domainmocks.NewLinkRepository(t)
	repo.EXPECT().On("GetSubscribersWithOptions", mock.Anything, url).Return(
		[]domain.SubscriberWithOptions{
			{ChatID: 1, Options: domain.CheckOptions{Filters: []string{"bug"}}},
			{ChatID: 2, Options: domain.CheckOptions{Filters: []string{"enhancement"}}},
		}, nil,
	).Once()
	repo.EXPECT().On("SaveLinkState", mock.Anything, mock.Anything).Return(nil).Once()

	checker := checkermocks.NewLinkChecker(t)
	checker.On("Supports", string(url)).Return(true).Once()
	checkerCalls := make([]domain.CheckOptions, 0, 2)
	checker.On("CheckUpdate", mock.Anything, mock.Anything, mock.Anything).
		Return(func(_ context.Context, link *domain.Link, options domain.CheckOptions) (bool, string, error) {
			checkerCalls = append(checkerCalls, options)
			now := time.Now()
			link.LastChecked = now
			if len(options.Filters) == 1 && options.Filters[0] == "bug" {
				link.LastUpdated = now
				return true, "bug update", nil
			}
			return false, "", nil
		}).
		Times(2)

	bot := appmocks.NewBotNotifier(t)
	sentUpdates := make([]botapi.LinkUpdate, 0, 1)
	bot.On("SendUpdate", mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			sentUpdates = append(sentUpdates, args.Get(1).(botapi.LinkUpdate))
		}).
		Return(nil).
		Once()

	s := &LinkScheduler{
		repLinks:  repo,
		botClient: bot,
		checkers:  []LinkChecker{checker},
		logger:    testLogger(),
		pageSize:  100,
		workers:   1,
		megaBatch: 100,
	}

	acc := &cycleFailureAcc{}
	link := &domain.Link{ID: 1, URL: url, LastChecked: time.Now().Add(-time.Hour), LastUpdated: time.Now().Add(-time.Hour)}
	s.checkLink(t.Context(), link, acc)

	require.Len(t, sentUpdates, 1)
	assert.ElementsMatch(t, []int64{1}, sentUpdates[0].TgChatIDs)
	assert.Equal(t, "bug update", *sentUpdates[0].Description)

	require.Len(t, checkerCalls, 2)
	var seenBug, seenEnh bool
	for _, call := range checkerCalls {
		if len(call.Filters) == 1 && call.Filters[0] == "bug" {
			seenBug = true
		}
		if len(call.Filters) == 1 && call.Filters[0] == "enhancement" {
			seenEnh = true
		}
	}
	assert.True(t, seenBug)
	assert.True(t, seenEnh)
}
