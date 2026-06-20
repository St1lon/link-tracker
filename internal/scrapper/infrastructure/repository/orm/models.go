package repositoryorm

import "time"

type Chat struct {
	ID     uint  `gorm:"primaryKey;autoIncrement"`
	ChatID int64 `gorm:"uniqueIndex;not null;column:chat_id"`
}

func (Chat) TableName() string { return "chats" }

type Link struct {
	ID            uint       `gorm:"primaryKey;autoIncrement"`
	URL           string     `gorm:"uniqueIndex;not null;column:url"`
	LastCheckedAt *time.Time `gorm:"column:last_checked_at"`
	LastUpdatedAt *time.Time `gorm:"column:last_updated_at"`

	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	Subscriptions []Subscription `gorm:"foreignKey:LinkID"`
}

func (Link) TableName() string { return "links" }

type Subscription struct {
	ID     uint              `gorm:"primaryKey;autoIncrement"`
	ChatID int64             `gorm:"index;not null;column:chat_id"`
	LinkID uint              `gorm:"index;not null;column:link_id"`
	Tags   []SubscriptionTag `gorm:"foreignKey:SubscriptionID"`
}

func (Subscription) TableName() string { return "subscriptions" }

type SubscriptionTag struct {
	ID             uint   `gorm:"primaryKey;autoIncrement"`
	SubscriptionID uint   `gorm:"index;not null;column:subscription_id"`
	Name           string `gorm:"not null;column:name"`
	Kind           string `gorm:"not null;column:kind"`
}

func (SubscriptionTag) TableName() string { return "subscription_tags" }

type OutboxEvent struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	Topic         string    `gorm:"not null;column:topic"`
	MessageKey    string    `gorm:"column:message_key"`
	Payload       []byte    `gorm:"type:bytea;not null;column:payload"`
	Status        string    `gorm:"not null;default:pending;column:status"`
	Attempts      int       `gorm:"not null;default:0;column:attempts"`
	MaxAttempts   int       `gorm:"not null;default:5;column:max_attempts"`
	NextAttemptAt time.Time `gorm:"not null;column:next_attempt_at"`
	LastError     string    `gorm:"column:last_error"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (OutboxEvent) TableName() string { return "outbox_events" }
