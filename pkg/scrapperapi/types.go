package scrapperapi

// LinkResponse — ссылка, возвращаемая Scrapper API.
type LinkResponse struct {
	ID      int64    `json:"id"`
	URL     string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}

// AddLinkRequest — тело запроса на добавление ссылки.
type AddLinkRequest struct {
	URL     string   `json:"link"`
	Tags    []string `json:"tags,omitempty"`
	Filters []string `json:"filters,omitempty"`
}

// RemoveLinkRequest — тело запроса на удаление ссылки.
type RemoveLinkRequest struct {
	URL string `json:"link"`
}

// ListLinksResponse — ответ со списком ссылок.
type ListLinksResponse struct {
	Links []LinkResponse `json:"links"`
	Size  int32          `json:"size"`
}
