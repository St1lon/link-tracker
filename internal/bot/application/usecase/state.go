package usecase

import "sync"

type ChatState int

const (
	StateIdle ChatState = iota
	StateTrackWaitingURL
	StateTrackWaitingTags
	StateUntrackWaitingURL
	StateAddTagWaitingURL
	StateAddTagWaitingTags
	StateDelTagWaitingURL
	StateDelTagWaitingTagName
)

type chatSession struct {
	State       ChatState
	PendingURL  string
	PendingTags []string
}

type StateManager struct {
	mu       sync.RWMutex
	sessions map[int64]*chatSession
}

func NewStateManager() *StateManager {
	return &StateManager{
		sessions: make(map[int64]*chatSession),
	}
}

func (sm *StateManager) get(chatID int64) *chatSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	if s, ok := sm.sessions[chatID]; ok {
		return s
	}
	return &chatSession{State: StateIdle}
}

func (sm *StateManager) set(chatID int64, s *chatSession) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions[chatID] = s
}

func (sm *StateManager) reset(chatID int64) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.sessions, chatID)
}
