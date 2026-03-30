package domain

type ChatId int64

type ChatRepository interface {
	Register(chatID ChatId) error
	Unregister(chatID ChatId) error
	IsExists(chatID ChatId) bool
}
