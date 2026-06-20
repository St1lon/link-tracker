package scheduler

import (
	"sync"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type cycleFailureAcc struct {
	mu     sync.Mutex
	byChat map[int64]map[string]string
}

type optionGroup struct {
	options domain.CheckOptions
	chatIDs []int64
}

type groupRunResult struct {
	chatIDs      []int64
	updated      bool
	description  string
	failureCause string
	state        domain.Link
}

func (a *cycleFailureAcc) add(chatID int64, url, reason string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.byChat == nil {
		a.byChat = make(map[int64]map[string]string)
	}
	m := a.byChat[chatID]
	if m == nil {
		m = make(map[string]string)
		a.byChat[chatID] = m
	}
	if _, exists := m[url]; !exists {
		m[url] = reason
	}
}
