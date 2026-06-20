package port

import "context"

type LinkResponse struct {
	URL     string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}

type ScrapperService interface {
	RegisterChat(ctx context.Context, chatID int64) error
	UnregisterChat(ctx context.Context, chatID int64) error
	AddLink(ctx context.Context, chatID int64, url string, tags []string) (*LinkResponse, error)
	RemoveLink(ctx context.Context, chatID int64, url string) (*LinkResponse, error)
	GetLinks(ctx context.Context, chatID int64) ([]LinkResponse, error)
	AddTags(ctx context.Context, chatID int64, url string, tags []string, kind string) (*LinkResponse, error)
	RemoveTags(ctx context.Context, chatID int64, url string, tags []string, kind string) (*LinkResponse, error)
}
