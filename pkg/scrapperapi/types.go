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

// SubscriptionTagResponse — тег или фильтр подписки.
type SubscriptionTagResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// ListSubscriptionTagsResponse — список тегов подписки.
type ListSubscriptionTagsResponse struct {
	Tags []SubscriptionTagResponse `json:"tags"`
}

// CreateSubscriptionTagRequest — создание тега/фильтра для пары chat + URL.
type CreateSubscriptionTagRequest struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// UpdateSubscriptionTagRequest — переименование тега/фильтра.
type UpdateSubscriptionTagRequest struct {
	URL     string `json:"url"`
	OldName string `json:"old_name"`
	NewName string `json:"new_name"`
	Kind    string `json:"kind"`
}

// DeleteSubscriptionTagRequest — удаление тега/фильтра.
type DeleteSubscriptionTagRequest struct {
	URL  string `json:"url"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}
