package domain

type Subscription struct {
	ChatID  ChatID
	LinkID  int64
	URL     URL
	Tags    []string
	Filters []string
}
