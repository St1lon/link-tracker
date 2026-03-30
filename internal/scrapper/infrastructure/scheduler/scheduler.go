package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"golang.org/x/sync/errgroup"
	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
)

type LinkChecker interface {
	Supports(url string) bool
	CheckUpdate(ctx context.Context, link *domain.Link, options domain.CheckOptions) (updated bool, description string, err error)
}


type LinkScheduler struct {
	repLinks  domain.LinkRepository
	botClient appclient.BotNotifier
	checkers  []LinkChecker
	scheduler gocron.Scheduler
	logger    *slog.Logger
	checkMu    sync.Mutex
}

func NewLinkScheduler(
	repLinks domain.LinkRepository,
	botClient appclient.BotNotifier,
	checkers []LinkChecker,
	logger *slog.Logger,
) (*LinkScheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}
	return &LinkScheduler{
		repLinks:  repLinks,
		botClient: botClient,
		checkers:  checkers,
		scheduler: s,
		logger:    logger,
	}, nil
}

func (ls *LinkScheduler) Start(interval time.Duration) error {
	_, err := ls.scheduler.NewJob(
		gocron.DurationJob(interval),
		gocron.NewTask(ls.checkAll),
	)
	if err != nil {
		return err
	}
	ls.scheduler.Start()
	ls.logger.Info("scheduler started", slog.Duration("interval", interval))
	return nil
}

func (ls *LinkScheduler) Stop() error {
	return ls.scheduler.Shutdown()
}

const checkTimeout = 5 * time.Minute

func (ls *LinkScheduler) checkAll() {
	if !ls.checkMu.TryLock() {
		ls.logger.Warn("skip check cycle: previous run is still in progress")
		return
	}
	defer ls.checkMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	links := ls.repLinks.GetAll()
	ls.logger.Info("checking links", slog.Int("count", len(links)))
	if len(links) == 0 {
		return
	}
	linkCheckWorkers := 10
	g, groupCtx := errgroup.WithContext(ctx)
	workers := linkCheckWorkers
	if len(links) < workers {
		workers = len(links)
	}
	g.SetLimit(workers)

	for _, link := range links {
		link := link
		g.Go(func() error {
			ls.checkLink(groupCtx, link)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		ls.logger.Warn("check cycle finished with error", slog.String("err", err.Error()))
	}
}

func (ls *LinkScheduler) checkLink(ctx context.Context, link *domain.Link) {
	checker := ls.findChecker(string(link.URL))
	if checker == nil {
		ls.logger.Debug("no checker for url", slog.String("url", string(link.URL)))
		return
	}

	options := ls.repLinks.GetCheckOptions(link.URL)
	updated, description, err := checker.CheckUpdate(ctx, link, options)
	if err != nil {
		ls.logger.Warn("check update failed",
			slog.String("url", string(link.URL)),
			slog.String("err", err.Error()))
		return
	}
	if !updated {
		return
	}

	chatIDs := ls.collectSubscribers(link)
	if len(chatIDs) == 0 {
		ls.logger.Debug("no subscribers for updated link", slog.String("url", string(link.URL)))
		return
	}

	url := string(link.URL)
	update := botapi.LinkUpdate{
		URL:         url,
		Description: &description,
		TgChatIds:   chatIDs,
	}

	if err := ls.botClient.SendUpdate(update); err != nil {
		ls.logger.Warn("send update failed",
			slog.String("url", url),
			slog.String("err", err.Error()))
		return
	}

	ls.logger.Info("update sent",
		slog.String("url", url),
		slog.Int("chats", len(chatIDs)))
}

func (ls *LinkScheduler) collectSubscribers(link *domain.Link) []int64 {
	subs := ls.repLinks.GetSubscribers(link.URL)
	result := make([]int64, 0, len(subs))
	for _, id := range subs {
		result = append(result, int64(id))
	}
	return result
}

func (ls *LinkScheduler) findChecker(url string) LinkChecker {
	for _, c := range ls.checkers {
		if c.Supports(url) {
			return c
		}
	}
	return nil
}
