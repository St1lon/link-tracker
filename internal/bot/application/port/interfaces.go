package port

type LinkResponse struct {
	URL     string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}

type ScrapperService interface {
	RegisterChat(chatID int64) error
	UnregisterChat(chatID int64) error
	AddLink(chatID int64, url string, tags []string) (*LinkResponse, error)
	RemoveLink(chatID int64, url string) (*LinkResponse, error)
	GetLinks(chatID int64) ([]LinkResponse, error)
}
