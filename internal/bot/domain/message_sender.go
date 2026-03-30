package domain

type MessageSender interface {
	Send(chatID int64, text string) error
}
