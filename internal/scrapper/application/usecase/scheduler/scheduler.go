package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	"golang.org/x/sync/errgroup"
)

type LinkScheduler struct {
	repLinks  domain.LinkRepository
	botClient appclient.BotNotifier
	txs       appclient.TransactionRunner
	checkers  []LinkChecker
	logger    *slog.Logger
	checkMu   sync.Mutex
	pageSize  int
	workers   int
	megaBatch int
}

func NewLinkScheduler(
	repLinks domain.LinkRepository,
	botClient appclient.BotNotifier,
	checkers []LinkChecker,
	logger *slog.Logger,
	linkPageSize int,
	linkWorkers int,
	megaBatchSize int,
	txs ...appclient.TransactionRunner,
) (*LinkScheduler, error) {
	if linkPageSize <= 0 {
		linkPageSize = 100
	}
	if linkWorkers <= 0 {
		linkWorkers = 10
	}
	if megaBatchSize <= 0 {
		megaBatchSize = 1000
	}
	return &LinkScheduler{
		repLinks:  repLinks,
		botClient: botClient,
		txs:       firstTxRunner(txs...),
		checkers:  checkers,
		logger:    logger,
		pageSize:  linkPageSize,
		workers:   linkWorkers,
		megaBatch: megaBatchSize,
	}, nil
}

const checkTimeout = 5 * time.Minute

func (ls *LinkScheduler) RunCheckCycle(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return ls.checkAll(ctx)
}

func (ls *LinkScheduler) CheckAll() {
	_ = ls.checkAll(context.Background())
}

func (ls *LinkScheduler) checkAll(parentCtx context.Context) error {
	if !ls.checkMu.TryLock() {
		ls.logger.Warn("skip check cycle: previous run is still in progress")
		return nil
	}
	defer ls.checkMu.Unlock()

	ctx, cancel := context.WithTimeout(parentCtx, checkTimeout)
	defer cancel()

	acc := &cycleFailureAcc{}
	var total int
	offset := 0

	for {
		batch := make([]*domain.Link, 0, ls.megaBatch)
		for len(batch) < ls.megaBatch {
			page, err := ls.repLinks.GetAllPaginated(ctx, ls.pageSize, offset)
			if err != nil {
				ls.logger.Warn("failed to get links", slog.String("err", err.Error()))
				ls.flushFailureReports(ctx, acc)
				return err
			}
			if len(page) == 0 {
				break
			}
			batch = append(batch, page...)
			offset += len(page)
			if len(page) < ls.pageSize {
				break
			}
		}
		if len(batch) == 0 {
			break
		}
		total += len(batch)
		ls.checkMegaBatch(ctx, batch, acc)
	}

	ls.logger.Info("checking links", slog.Int("count", total))
	ls.flushFailureReports(ctx, acc)
	return nil
}

func (ls *LinkScheduler) checkMegaBatch(ctx context.Context, links []*domain.Link, acc *cycleFailureAcc) {
	if len(links) == 0 {
		return
	}
	chunks := splitEvenly(links, ls.workers)
	g, groupCtx := errgroup.WithContext(ctx)
	g.SetLimit(len(chunks))

	for _, chunk := range chunks {
		g.Go(func() error {
			for _, link := range chunk {
				ls.checkLink(groupCtx, link, acc)
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		ls.logger.Warn("check mega-batch finished with error", slog.String("err", err.Error()))
	}
}

func (ls *LinkScheduler) flushFailureReports(ctx context.Context, acc *cycleFailureAcc) {
	acc.mu.Lock()
	chats := acc.byChat
	acc.byChat = nil
	acc.mu.Unlock()
	if len(chats) == 0 {
		return
	}
	for chatID, urlMap := range chats {
		failures := make([]botapi.LinkCheckFailure, 0, len(urlMap))
		for u, r := range urlMap {
			failures = append(failures, botapi.LinkCheckFailure{URL: u, Reason: r})
		}
		report := botapi.CheckFailuresReport{TgChatID: chatID, Failures: failures}
		if err := ls.botClient.SendCheckFailures(ctx, report); err != nil {
			ls.logger.Warn("failed to send check failure report",
				slog.Int64("chat_id", chatID),
				slog.String("err", err.Error()))
		}
	}
}

func (ls *LinkScheduler) recordFailure(ctx context.Context, acc *cycleFailureAcc, url domain.URL, reason string) {
	if acc == nil {
		return
	}
	subs, err := ls.repLinks.GetSubscribers(ctx, url)
	if err != nil {
		ls.logger.Warn("failed to get subscribers for failure report",
			slog.String("url", string(url)),
			slog.String("err", err.Error()))
		return
	}
	for _, cid := range subs {
		acc.add(int64(cid), string(url), reason)
	}
}

func (ls *LinkScheduler) checkLink(ctx context.Context, link *domain.Link, acc *cycleFailureAcc) {
	if ls.txs != nil {
		if err := ls.txs.Run(ctx, func(txCtx context.Context) error {
			return ls.processLink(txCtx, link, acc)
		}); err != nil {
			ls.logger.Warn("check link transaction failed", slog.String("url", string(link.URL)), slog.String("err", err.Error()))
		}
		return
	}
	if err := ls.processLink(ctx, link, acc); err != nil {
		ls.logger.Warn("check link failed", slog.String("url", string(link.URL)), slog.String("err", err.Error()))
	}
}

func (ls *LinkScheduler) processLink(ctx context.Context, link *domain.Link, acc *cycleFailureAcc) error {
	checker := ls.findChecker(string(link.URL))
	if checker == nil {
		ls.logger.Debug("no checker for url", slog.String("url", string(link.URL)))
		ls.recordFailure(ctx, acc, link.URL, "нет поддерживаемого чекера для этого URL")
		return nil
	}

	groups, err := ls.loadOptionGroups(ctx, link.URL)
	if err != nil {
		ls.logger.Warn("failed to load subscriber options",
			slog.String("url", string(link.URL)),
			slog.String("err", err.Error()))
		ls.recordFailure(ctx, acc, link.URL, "failed to load subscribers: "+err.Error())
		return err
	}
	if len(groups) == 0 {
		ls.logger.Debug("no subscribers for link", slog.String("url", string(link.URL)))
		return nil
	}

	results, nextState := ls.runChecksByGroup(ctx, checker, link, groups)
	if dispatchErr := ls.dispatchResults(ctx, link.URL, results, acc); dispatchErr != nil {
		return dispatchErr
	}

	link.LastChecked = nextState.LastChecked
	link.LastUpdated = nextState.LastUpdated
	if saveErr := ls.repLinks.SaveLinkState(ctx, link); saveErr != nil {
		ls.logger.Warn("failed to save link state after check",
			slog.String("url", string(link.URL)),
			slog.String("err", saveErr.Error()))
		ls.recordFailure(ctx, acc, link.URL, "failed to save state: "+saveErr.Error())
		return saveErr
	}
	return nil
}

func (ls *LinkScheduler) loadOptionGroups(ctx context.Context, url domain.URL) ([]optionGroup, error) {
	subs, err := ls.repLinks.GetSubscribersWithOptions(ctx, url)
	if err != nil {
		return nil, err
	}
	if len(subs) == 0 {
		return nil, nil
	}

	groupMap := make(map[string]*optionGroup)
	for _, sub := range subs {
		key := checkOptionsKey(sub.Options)
		grp := groupMap[key]
		if grp == nil {
			grp = &optionGroup{options: sub.Options}
			groupMap[key] = grp
		}
		grp.chatIDs = append(grp.chatIDs, int64(sub.ChatID))
	}

	groups := make([]optionGroup, 0, len(groupMap))
	for _, grp := range groupMap {
		groups = append(groups, *grp)
	}
	return groups, nil
}

func (ls *LinkScheduler) runChecksByGroup(ctx context.Context, checker LinkChecker, link *domain.Link, groups []optionGroup) ([]groupRunResult, domain.Link) {
	base := *link
	nextState := *link
	results := make([]groupRunResult, 0, len(groups))

	for _, grp := range groups {
		local := base
		updated, description, err := checker.CheckUpdate(ctx, &local, grp.options)
		res := groupRunResult{chatIDs: grp.chatIDs, updated: updated, description: description, state: local}
		if err != nil {
			res.failureCause = "check failed: " + err.Error()
			results = append(results, res)
			continue
		}
		if local.LastChecked.After(nextState.LastChecked) {
			nextState.LastChecked = local.LastChecked
		}
		if local.LastUpdated.After(nextState.LastUpdated) {
			nextState.LastUpdated = local.LastUpdated
		}
		results = append(results, res)
	}
	return results, nextState
}

func (ls *LinkScheduler) dispatchResults(ctx context.Context, url domain.URL, results []groupRunResult, acc *cycleFailureAcc) error {
	var firstErr error
	for _, res := range results {
		if res.failureCause != "" {
			ls.logger.Warn("check update failed",
				slog.String("url", string(url)),
				slog.String("err", res.failureCause))
			for _, id := range res.chatIDs {
				acc.add(id, string(url), res.failureCause)
			}
			continue
		}
		if !res.updated {
			continue
		}

		desc := res.description
		update := botapi.LinkUpdate{URL: string(url), Description: &desc, TgChatIDs: res.chatIDs}
		if err := ls.botClient.SendUpdate(ctx, update); err != nil {
			ls.logger.Warn("send update failed",
				slog.String("url", string(url)),
				slog.String("err", err.Error()))
			for _, id := range res.chatIDs {
				acc.add(id, string(url), "failed to send notification: "+err.Error())
			}
			if firstErr == nil {
				firstErr = fmt.Errorf("send update failed: %w", err)
			}
			continue
		}
		ls.logger.Info("update sent", slog.String("url", string(url)), slog.Int("chats", len(res.chatIDs)))
	}
	return firstErr
}

func firstTxRunner(runners ...appclient.TransactionRunner) appclient.TransactionRunner {
	if len(runners) == 0 {
		return nil
	}
	return runners[0]
}

func checkOptionsKey(opts domain.CheckOptions) string {
	tags := append([]string(nil), opts.Tags...)
	filters := append([]string(nil), opts.Filters...)
	tags = normalizeForKey(tags)
	filters = normalizeForKey(filters)
	return "t=" + strings.Join(tags, ",") + "|f=" + strings.Join(filters, ",")
}

func normalizeForKey(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

func (ls *LinkScheduler) findChecker(url string) LinkChecker {
	for _, c := range ls.checkers {
		if c.Supports(url) {
			return c
		}
	}
	return nil
}
