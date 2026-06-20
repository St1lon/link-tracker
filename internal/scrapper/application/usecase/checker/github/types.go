package github

import (
	"encoding/json"
	"time"
)

type issue struct {
	Number      int             `json:"number"`
	Title       string          `json:"title"`
	UpdatedAt   time.Time       `json:"updated_at"`
	PullRequest json.RawMessage `json:"pull_request"`
	User        struct {
		Login string `json:"login"`
	}
	CreatedAt time.Time `json:"created_at"`
	Body      string    `json:"body"`
}

type pullRequest struct {
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updated_at"`
	User      struct {
		Login string `json:"login"`
	}
	CreatedAt time.Time `json:"created_at"`
	Body      string    `json:"body"`
}
