package domain

type Subscription struct {
	ChatID  ChatId
	LinkID  int64
	URL     URL
	Tags    []string
	Filters []string
}
