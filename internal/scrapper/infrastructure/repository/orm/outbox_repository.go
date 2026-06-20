package repositoryorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
)

const (
	defaultMaxAttempts = 5
	defaultLimit       = 100
	maxErrorLength     = 1000
	trimmedErrorSuffix = 997
)

type OutboxRepository struct {
	ormConn
}

func NewOrmOutboxRepository(db *gorm.DB) *OutboxRepository {
	return &OutboxRepository{ormConn: ormConn{db: db}}
}

func (r *OutboxRepository) Enqueue(ctx context.Context, event port.OutboxEvent) error {
	db := r.session(ctx)
	ormEvent := &OutboxEvent{
		Topic:         event.Topic,
		MessageKey:    event.MessageKey,
		Payload:       append([]byte(nil), event.Payload...),
		MaxAttempts:   nonZero(event.MaxAttempts, defaultMaxAttempts),
		Status:        "pending",
		Attempts:      0,
		NextAttemptAt: time.Now(),
	}
	return db.Create(ormEvent).Error
}

func (r *OutboxRepository) FetchPending(ctx context.Context, limit int) ([]port.OutboxEvent, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	db := r.session(ctx)
	var ormEvents []OutboxEvent
	if err := db.
		Where("status = ? AND next_attempt_at <= ?", "pending", time.Now()).
		Order("id").
		Limit(limit).
		Find(&ormEvents).Error; err != nil {
		return nil, err
	}

	events := make([]port.OutboxEvent, 0, len(ormEvents))
	for _, ormEvent := range ormEvents {
		events = append(events, port.OutboxEvent{
			ID:          int64(ormEvent.ID),
			Topic:       ormEvent.Topic,
			MessageKey:  ormEvent.MessageKey,
			Payload:     append([]byte(nil), ormEvent.Payload...),
			Attempts:    ormEvent.Attempts,
			MaxAttempts: ormEvent.MaxAttempts,
		})
	}
	return events, nil
}

func (r *OutboxRepository) MarkSent(ctx context.Context, id int64) error {
	db := r.session(ctx)
	return db.Model(&OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     "sent",
			"updated_at": time.Now(),
		}).Error
}

func (r *OutboxRepository) MarkRetryOrFail(ctx context.Context, id int64, retryDelay time.Duration, lastError string) error {
	db := r.session(ctx)

	// Определяем новый статус и дату следующей попытки
	var newStatus string
	var nextAttemptAt time.Time

	// Получим текущий объект
	var ormEvent OutboxEvent
	if err := db.First(&ormEvent, id).Error; err != nil {
		return err
	}

	newAttempts := ormEvent.Attempts + 1
	if newAttempts >= ormEvent.MaxAttempts {
		newStatus = "failed"
		nextAttemptAt = ormEvent.NextAttemptAt // не меняем
	} else {
		newStatus = "pending"
		sec := int64(retryDelay / time.Second)
		if sec <= 0 {
			sec = 1
		}
		nextAttemptAt = time.Now().Add(time.Duration(sec) * time.Second)
	}

	trimmedError := trimErr(lastError)

	return db.Model(&OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"attempts":        newAttempts,
			"status":          newStatus,
			"next_attempt_at": nextAttemptAt,
			"last_error":      trimmedError,
			"updated_at":      time.Now(),
		}).Error
}

func trimErr(errText string) string {
	if len(errText) <= maxErrorLength {
		return errText
	}
	return fmt.Sprintf("%s...", errText[:trimmedErrorSuffix])
}

func nonZero(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

func (r *OutboxRepository) MarkSentBatch(ctx context.Context, ids []int64) error {
	db := r.session(ctx)
	return db.Model(&OutboxEvent{}).
		Where("id IN (?)", ids).
		Updates(map[string]interface{}{
			"status":     "sent",
			"updated_at": time.Now(),
		}).Error
}

var _ port.OutboxRepository = (*OutboxRepository)(nil)
