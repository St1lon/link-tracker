package botapi

type LinkUpdate struct {
	ID          int64   `json:"id,omitempty"`
	URL         string  `json:"url"`
	Description *string `json:"description,omitempty"`
	TgChatIDs   []int64 `json:"tgChatIDs"`
}

type LinkCheckFailure struct {
	URL    string `json:"url"`
	Reason string `json:"reason"`
}

type CheckFailuresReport struct {
	TgChatID int64              `json:"tgChatID"`
	Failures []LinkCheckFailure `json:"failures"`
}

type APIErrorResponse struct {
	Description      string   `json:"description"`
	Code             string   `json:"code"`
	ExceptionName    *string  `json:"exceptionName,omitempty"`
	ExceptionMessage *string  `json:"exceptionMessage,omitempty"`
	Stacktrace       []string `json:"stacktrace,omitempty"`
}
