package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type UpdatePublisher interface {
	Publish(ctx context.Context, update domain.ProcessedUpdate) error
}

type ProcessUpdateUseCase struct {
	filterCfg        domain.FilterConfig
	summarizationCfg domain.SummarizationConfig
	groupingCfg      domain.GroupingConfig
	summarizer       domain.Summarizer
	prioritizer      domain.Prioritizer
	publisher        UpdatePublisher
	logger           *slog.Logger

	mu     sync.Mutex
	groups map[int64]*chatGroup
}

type chatGroup struct {
	updates []domain.ProcessedUpdate
	timer   *time.Timer
}

func New(
	filterCfg domain.FilterConfig,
	summarizationCfg domain.SummarizationConfig,
	groupingCfg domain.GroupingConfig,
	summarizer domain.Summarizer,
	prioritizer domain.Prioritizer,
	publisher UpdatePublisher,
	logger *slog.Logger,
) *ProcessUpdateUseCase {
	if prioritizer == nil {
		prioritizer = domain.NewKeywordPrioritizer(domain.PrioritizationConfig{})
	}

	return &ProcessUpdateUseCase{
		filterCfg:        filterCfg,
		summarizationCfg: summarizationCfg,
		groupingCfg:      groupingCfg,
		summarizer:       summarizer,
		prioritizer:      prioritizer,
		publisher:        publisher,
		logger:           logger,
		groups:           make(map[int64]*chatGroup),
	}
}

func (u *ProcessUpdateUseCase) Process(ctx context.Context, update domain.RawUpdate) error {
	if !domain.Filter(update, u.filterCfg) {
		u.logger.Info("ai-agent: update filtered out",
			slog.Int64("id", update.ID),
			slog.String("author", update.Author),
		)
		return nil
	}

	description, err := domain.MaybeSummarize(ctx, update.Description, u.summarizationCfg, u.summarizer)
	if err != nil {
		u.logger.Warn("ai-agent: summarisation failed, using original text",
			slog.Int64("id", update.ID),
			slog.String("error", err.Error()),
		)
		description = update.Description
	}

	processed := domain.ProcessedUpdate{
		ID:          update.ID,
		URL:         update.URL,
		Description: description,
		TgChatIDs:   update.TgChatIDs,
		Priority:    u.prioritizer.Prioritize(update.Description),
	}

	if u.groupingCfg.Window <= 0 {
		return u.publisher.Publish(ctx, processed)
	}
	u.enqueue(processed)
	return nil
}

func (u *ProcessUpdateUseCase) Flush() error {
	u.mu.Lock()
	groups := u.groups
	u.groups = make(map[int64]*chatGroup)
	for _, group := range groups {
		if group.timer != nil {
			group.timer.Stop()
		}
	}
	u.mu.Unlock()

	var result error
	for chatID, group := range groups {
		if err := u.publishGrouped(chatID, group.updates); err != nil {
			result = err
		}
	}
	return result
}

func (u *ProcessUpdateUseCase) Close() error {
	return u.Flush()
}

func (u *ProcessUpdateUseCase) enqueue(update domain.ProcessedUpdate) {
	for _, chatID := range update.TgChatIDs {
		perChat := update
		perChat.TgChatIDs = []int64{chatID}

		u.mu.Lock()
		group, exists := u.groups[chatID]
		if !exists {
			group = &chatGroup{}
			u.groups[chatID] = group
			group.timer = time.AfterFunc(u.groupingCfg.Window, func() {
				if err := u.flushChat(chatID); err != nil {
					u.logger.Error("ai-agent: grouped update publish failed",
						slog.Int64("tg_chat_id", chatID),
						slog.String("error", err.Error()),
					)
				}
			})
		}
		group.updates = append(group.updates, perChat)
		u.mu.Unlock()
	}
}

func (u *ProcessUpdateUseCase) flushChat(chatID int64) error {
	u.mu.Lock()
	group, ok := u.groups[chatID]
	if ok {
		delete(u.groups, chatID)
	}
	u.mu.Unlock()

	if !ok {
		return nil
	}
	return u.publishGrouped(chatID, group.updates)
}

func (u *ProcessUpdateUseCase) publishGrouped(chatID int64, updates []domain.ProcessedUpdate) error {
	if len(updates) == 0 {
		return nil
	}
	if len(updates) == 1 {
		return u.publisher.Publish(context.Background(), updates[0])
	}

	grouped := domain.ProcessedUpdate{
		ID:        updates[0].ID,
		URL:       firstNonEmptyURL(updates),
		TgChatIDs: []int64{chatID},
		Priority:  maxUpdatePriority(updates),
	}

	var descriptions []string
	for i, update := range updates {
		descriptions = append(descriptions, fmt.Sprintf("%d. %s", i+1, updateDescriptionWithURL(update)))
	}
	grouped.Description = strings.Join(descriptions, "\n")

	return u.publisher.Publish(context.Background(), grouped)
}

func maxUpdatePriority(updates []domain.ProcessedUpdate) domain.Priority {
	highest := domain.PriorityLow
	for _, update := range updates {
		highest = domain.MaxPriority(highest, update.Priority)
	}
	return highest
}

func firstNonEmptyURL(updates []domain.ProcessedUpdate) string {
	for _, update := range updates {
		if strings.TrimSpace(update.URL) != "" {
			return update.URL
		}
	}
	return ""
}

func updateDescriptionWithURL(update domain.ProcessedUpdate) string {
	if strings.TrimSpace(update.URL) == "" {
		return update.Description
	}
	return fmt.Sprintf("%s (%s)", update.Description, update.URL)
}
