package botapi

type LinkUpdate struct {
	ID          *int64  `json:"id,omitempty"`
	URL         string  `json:"url"`
	Description *string `json:"description,omitempty"`
	TgChatIds   []int64 `json:"tgChatIds"`
}

type ApiErrorResponse struct {
	Description      string   `json:"description"`
	Code             string   `json:"code"`
	ExceptionName    *string  `json:"exceptionName,omitempty"`
	ExceptionMessage *string  `json:"exceptionMessage,omitempty"`
	Stacktrace       []string `json:"stacktrace,omitempty"`
}
