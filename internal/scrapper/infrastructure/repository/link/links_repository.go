package repository_link

import (
	"sync"
	"sync/atomic"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/utils"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

type subscriptionMeta struct {
	Tags    []string
	Filters []string
}

type MemoryLinkRepository struct {
	links      map[domain.URL]*domain.Link                      
	subsByChat map[domain.ChatId]map[domain.URL]subscriptionMeta 
	subsByURL  map[domain.URL]map[domain.ChatId]subscriptionMeta
	mu         sync.RWMutex
	nextID     int64
}

func NewMemoryLinkRepository() *MemoryLinkRepository {
	return &MemoryLinkRepository{
		links:      make(map[domain.URL]*domain.Link),
		subsByChat: make(map[domain.ChatId]map[domain.URL]subscriptionMeta),
		subsByURL:  make(map[domain.URL]map[domain.ChatId]subscriptionMeta),
	}
}


func (r *MemoryLinkRepository) hasSubscription(chatID domain.ChatId, url domain.URL) bool {
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return false
	}
	_, exists = byChat[url]
	return exists
}

func (r *MemoryLinkRepository) ensureMaps(chatID domain.ChatId, url domain.URL) {
	if _, exists := r.subsByChat[chatID]; !exists {
		r.subsByChat[chatID] = make(map[domain.URL]subscriptionMeta)
	}
	if _, exists := r.subsByURL[url]; !exists {
		r.subsByURL[url] = make(map[domain.ChatId]subscriptionMeta)
	}
}

func toTrackedLink(link *domain.Link, sub subscriptionMeta) *domain.TrackedLink {
	return &domain.TrackedLink{
		ID:          link.ID,
		URL:         link.URL,
		Tags:        utils.CloneStrings(sub.Tags),
		Filters:     utils.CloneStrings(sub.Filters),
		LastChecked: link.LastChecked,
		LastUpdated: link.LastUpdated,
	}
}

func (r *MemoryLinkRepository) Add(chatID domain.ChatId, link *domain.Link, sub *domain.Subscription) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hasSubscription(chatID, link.URL) {
		return pkgerror.ErrAddLinkAlreadyExists
	}

	canonical, exists := r.links[link.URL]
	if !exists {
		canonical = &domain.Link{
			ID:  atomic.AddInt64(&r.nextID, 1),
			URL: link.URL,
		}
		r.links[link.URL] = canonical
	}

	r.ensureMaps(chatID, link.URL)
	meta := subscriptionMeta{}
	if sub != nil {
		meta.Tags = utils.CloneStrings(sub.Tags)
		meta.Filters = utils.CloneStrings(sub.Filters)
	}
	r.subsByChat[chatID][link.URL] = meta
	r.subsByURL[link.URL][chatID] = meta

	link.ID = canonical.ID
	if sub != nil {
		sub.ChatID = chatID
		sub.LinkID = canonical.ID
		sub.URL = link.URL
		sub.Tags = utils.CloneStrings(sub.Tags)
		sub.Filters = utils.CloneStrings(sub.Filters)
	}
	return nil
}

func (r *MemoryLinkRepository) Remove(chatID domain.ChatId, link *domain.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, exists := r.links[link.URL]
	if !exists {
		return pkgerror.ErrLinkNotFound
	}
	if !r.hasSubscription(chatID, link.URL) {
		return pkgerror.ErrRemoveLinkDoesntExistOnChat
	}

	delete(r.subsByChat[chatID], link.URL)
	if len(r.subsByChat[chatID]) == 0 {
		delete(r.subsByChat, chatID)
	}
	delete(r.subsByURL[link.URL], chatID)
	if len(r.subsByURL[link.URL]) == 0 {
		delete(r.links, link.URL)
		delete(r.subsByURL, link.URL)
	}
	return nil
}

func (r *MemoryLinkRepository) GetByChatID(chatID domain.ChatId) []*domain.TrackedLink {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return nil
	}
	result := make([]*domain.TrackedLink, 0, len(byChat))
	for url, sub := range byChat {
		canonical, ok := r.links[url]
		if !ok {
			continue
		}
		result = append(result, toTrackedLink(canonical, sub))
	}
	return result
}

func (r *MemoryLinkRepository) GetByOptions(chatID domain.ChatId, tag string) []*domain.TrackedLink {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return nil
	}
	result := make([]*domain.TrackedLink, 0)
	for url, sub := range byChat {
		found := false
		for _, label := range sub.Tags {
			if label == tag {
				found = true
				break
			}
		}
		if !found {
			for _, label := range sub.Filters {
				if label == tag {
					found = true
					break
				}
			}
		}
		if !found {
			continue
		}
		canonical, ok := r.links[url]
		if !ok {
			continue
		}
		result = append(result, toTrackedLink(canonical, sub))
	}
	return result
}

func (r *MemoryLinkRepository) GetAll() []*domain.Link {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*domain.Link, 0, len(r.links))
	for _, link := range r.links {
		result = append(result, link)
	}
	return result
}

func (r *MemoryLinkRepository) GetSubscribers(url domain.URL) []domain.ChatId {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byURL, exists := r.subsByURL[url]
	if !exists {
		return nil
	}
	result := make([]domain.ChatId, 0, len(byURL))
	for chatID := range byURL {
		result = append(result, chatID)
	}
	return result
}

func (r *MemoryLinkRepository) GetCheckOptions(url domain.URL) domain.CheckOptions {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byURL, exists := r.subsByURL[url]
	if !exists {
		return domain.CheckOptions{}
	}
	tags := make([]string, 0)
	filters := make([]string, 0)
	for _, sub := range byURL {
		tags = append(tags, sub.Tags...)
		filters = append(filters, sub.Filters...)
	}
	return domain.CheckOptions{Tags: utils.Unique(tags), Filters: utils.Unique(filters)}
}
