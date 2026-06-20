package stackoverflow

type soOwner struct {
	DisplayName string `json:"display_name"`
}

type Answer struct {
	AnswerID     int64   `json:"answer_id"`
	CreationDate int64   `json:"creation_date"`
	Body         string  `json:"body"`
	Owner        soOwner `json:"owner"`
}

func (a Answer) GetCreationDate() int64 { return a.CreationDate }
func (a Answer) GetBody() string        { return a.Body }

type Comment struct {
	CommentID    int64   `json:"comment_id"`
	CreationDate int64   `json:"creation_date"`
	Body         string  `json:"body"`
	Owner        soOwner `json:"owner"`
}

func (c Comment) GetCreationDate() int64 { return c.CreationDate }
func (c Comment) GetBody() string        { return c.Body }

type AnswerResponse struct {
	Items []Answer `json:"items"`
}

type CommentResponse struct {
	Items []Comment `json:"items"`
}

type QuestionResponse struct {
	Items []struct {
		Title string `json:"title"`
	} `json:"items"`
}
