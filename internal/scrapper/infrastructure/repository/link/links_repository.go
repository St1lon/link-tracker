package repositorylink

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
	utils "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/extensions"
)

const (
	kindTag    = "tag"
	kindFilter = "filter"
)

type subscriptionMeta struct {
	Tags    []string
	Filters []string
}

type MemoryLinkRepository struct {
	links      map[domain.URL]*domain.Link
	subsByChat map[domain.ChatID]map[domain.URL]subscriptionMeta
	subsByURL  map[domain.URL]map[domain.ChatID]subscriptionMeta
	mu         sync.RWMutex
	nextID     int64
	nextSubID  int64
}

func NewMemoryLinkRepository() *MemoryLinkRepository {
	return &MemoryLinkRepository{
		links:      make(map[domain.URL]*domain.Link),
		subsByChat: make(map[domain.ChatID]map[domain.URL]subscriptionMeta),
		subsByURL:  make(map[domain.URL]map[domain.ChatID]subscriptionMeta),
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

func (r *MemoryLinkRepository) UpsertURL(ctx context.Context, url domain.URL) (int64, error) {
	defer r.withLock(ctx)()
	canonical, exists := r.links[url]
	if !exists {
		canonical = &domain.Link{
			ID:  atomic.AddInt64(&r.nextID, 1),
			URL: url,
		}
		r.links[url] = canonical
	}
	return canonical.ID, nil
}

func (r *MemoryLinkRepository) GetIDByURL(ctx context.Context, url domain.URL) (int64, error) {
	defer r.withRLock(ctx)()
	l, ok := r.links[url]
	if !ok {
		return 0, pkgerror.ErrLinkNotFound
	}
	return l.ID, nil
}

func (r *MemoryLinkRepository) DeleteByID(ctx context.Context, linkID int64) error {
	defer r.withLock(ctx)()
	var url domain.URL
	for u, l := range r.links {
		if l.ID == linkID {
			url = u
			break
		}
	}
	if url == "" {
		return nil
	}
	byURL := r.subsByURL[url]
	for chatID := range byURL {
		delete(r.subsByChat[chatID], url)
		if len(r.subsByChat[chatID]) == 0 {
			delete(r.subsByChat, chatID)
		}
	}
	delete(r.subsByURL, url)
	delete(r.links, url)
	return nil
}

func (r *MemoryLinkRepository) Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error) {
	defer r.withLock(ctx)()
	var url domain.URL
	for u, l := range r.links {
		if l.ID == linkID {
			url = u
			break
		}
	}
	if url == "" {
		return 0, pkgerror.ErrLinkNotFound
	}
	if r.hasSubscription(chatID, url) {
		return 0, pkgerror.ErrAddLinkAlreadyExists
	}
	r.ensureMaps(chatID, url)
	empty := subscriptionMeta{}
	r.subsByChat[chatID][url] = empty
	r.subsByURL[url][chatID] = empty
	return atomic.AddInt64(&r.nextSubID, 1), nil
}

func (r *MemoryLinkRepository) DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error) {
	defer r.withLock(ctx)()
	var url domain.URL
	for u, l := range r.links {
		if l.ID == linkID {
			url = u
			break
		}
	}
	if url == "" {
		return false, nil
	}
	if !r.hasSubscription(chatID, url) {
		return false, nil
	}
	delete(r.subsByChat[chatID], url)
	if len(r.subsByChat[chatID]) == 0 {
		delete(r.subsByChat, chatID)
	}
	delete(r.subsByURL[url], chatID)
	if len(r.subsByURL[url]) == 0 {
		delete(r.links, url)
		delete(r.subsByURL, url)
	}
	return true, nil
}

func (r *MemoryLinkRepository) CountByLinkID(ctx context.Context, linkID int64) (int64, error) {
	defer r.withRLock(ctx)()
	var n int64
	for url, byChat := range r.subsByURL {
		l, ok := r.links[url]
		if !ok || l.ID != linkID {
			continue
		}
		n += int64(len(byChat))
	}
	return n, nil
}

func (r *MemoryLinkRepository) GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	defer r.withRLock(ctx)()
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return []*domain.TrackedLink{}, nil
	}
	result := make([]*domain.TrackedLink, 0, len(byChat))
	for url, sub := range byChat {
		canonical, ok := r.links[url]
		if !ok {
			continue
		}
		result = append(result, toTrackedLink(canonical, sub))
	}
	return result, nil
}

func (r *MemoryLinkRepository) GetByOptions(ctx context.Context, chatID domain.ChatID, tag string) ([]*domain.TrackedLink, error) {
	defer r.withRLock(ctx)()
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return []*domain.TrackedLink{}, nil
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
	return result, nil
}

func (r *MemoryLinkRepository) GetAll(ctx context.Context) ([]*domain.Link, error) {
	defer r.withRLock(ctx)()
	result := make([]*domain.Link, 0, len(r.links))
	for _, link := range r.links {
		result = append(result, link)
	}
	return result, nil
}

func (r *MemoryLinkRepository) GetAllPaginated(ctx context.Context, limit, offset int) ([]*domain.Link, error) {
	if limit <= 0 {
		return nil, nil
	}
	if offset < 0 {
		offset = 0
	}
	defer r.withRLock(ctx)()
	result := make([]*domain.Link, 0, len(r.links))
	for _, link := range r.links {
		result = append(result, link)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	if offset >= len(result) {
		return nil, nil
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], nil
}

func (r *MemoryLinkRepository) SaveLinkState(ctx context.Context, link *domain.Link) error {
	if link == nil {
		return pkgerror.New("SaveLinkState", "link is nil")
	}
	defer r.withLock(ctx)()
	var canonical *domain.Link
	for _, l := range r.links {
		if l.ID == link.ID {
			canonical = l
			break
		}
	}
	if canonical == nil {
		return pkgerror.ErrLinkNotFound
	}
	canonical.LastChecked = link.LastChecked
	canonical.LastUpdated = link.LastUpdated
	return nil
}

func (r *MemoryLinkRepository) GetSubscribers(ctx context.Context, url domain.URL) ([]domain.ChatID, error) {
	defer r.withRLock(ctx)()
	byURL, exists := r.subsByURL[url]
	if !exists {
		return nil, nil
	}
	result := make([]domain.ChatID, 0, len(byURL))
	for chatID := range byURL {
		result = append(result, chatID)
	}
	return result, nil
}

func (r *MemoryLinkRepository) GetSubscribersWithOptions(ctx context.Context, url domain.URL) ([]domain.SubscriberWithOptions, error) {
	defer r.withRLock(ctx)()
	byURL, exists := r.subsByURL[url]
	if !exists {
		return nil, nil
	}
	out := make([]domain.SubscriberWithOptions, 0, len(byURL))
	for chatID, sub := range byURL {
		out = append(out, domain.SubscriberWithOptions{
			ChatID: chatID,
			Options: domain.CheckOptions{
				Tags:    utils.Unique(utils.CloneStrings(sub.Tags)),
				Filters: utils.Unique(utils.CloneStrings(sub.Filters)),
			},
		})
	}
	return out, nil
}

func (r *MemoryLinkRepository) GetCheckOptions(ctx context.Context, url domain.URL) (domain.CheckOptions, error) {
	defer r.withRLock(ctx)()
	byURL, exists := r.subsByURL[url]
	if !exists {
		return domain.CheckOptions{}, nil
	}
	tags := make([]string, 0)
	filters := make([]string, 0)
	for _, sub := range byURL {
		tags = append(tags, sub.Tags...)
		filters = append(filters, sub.Filters...)
	}
	return domain.CheckOptions{Tags: utils.Unique(tags), Filters: utils.Unique(filters)}, nil
}

func memoryNormalizeKind(kind string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case kindTag:
		return kindTag, nil
	case kindFilter:
		return kindFilter, nil
	default:
		return "", pkgerror.ErrSubscriptionTagInvalidKind
	}
}

func removeFirstString(ss []string, v string) ([]string, bool) {
	for i, x := range ss {
		if x == v {
			return append(ss[:i], ss[i+1:]...), true
		}
	}
	return ss, false
}

func stringSliceContains(ss []string, v string) bool {
	for _, x := range ss {
		if x == v {
			return true
		}
	}
	return false
}

func (r *MemoryLinkRepository) ListByChatAndURL(ctx context.Context, chatID domain.ChatID, url domain.URL) ([]domain.SubscriptionTag, error) {
	defer r.withRLock(ctx)()
	meta, ok := r.getMetaRLocked(chatID, url)
	if !ok {
		return nil, nil
	}
	var out []domain.SubscriptionTag
	var id int64 = 1
	for _, name := range meta.Tags {
		out = append(out, domain.SubscriptionTag{ID: id, Name: name, Kind: "tag"})
		id++
	}
	for _, name := range meta.Filters {
		out = append(out, domain.SubscriptionTag{ID: id, Name: name, Kind: "filter"})
		id++
	}
	return out, nil
}

func (r *MemoryLinkRepository) Create(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	k, err := memoryNormalizeKind(kind)
	if err != nil {
		return err
	}
	defer r.withLock(ctx)()
	meta, ok := r.getMetaRLocked(chatID, url)
	if !ok {
		return pkgerror.ErrSubscriptionNotFound
	}
	if k == "tag" {
		if stringSliceContains(meta.Tags, name) {
			return pkgerror.ErrSubscriptionTagAlreadyExists
		}
		meta.Tags = append(meta.Tags, name)
	} else {
		if stringSliceContains(meta.Filters, name) {
			return pkgerror.ErrSubscriptionTagAlreadyExists
		}
		meta.Filters = append(meta.Filters, name)
	}
	r.writeMetaLocked(chatID, url, meta)
	return nil
}

func (r *MemoryLinkRepository) Update(ctx context.Context, chatID domain.ChatID, url domain.URL, oldName, newName, kind string) error {
	k, err := memoryNormalizeKind(kind)
	if err != nil {
		return err
	}
	if oldName == newName {
		return nil
	}
	defer r.withLock(ctx)()
	meta, ok := r.getMetaRLocked(chatID, url)
	if !ok {
		return pkgerror.ErrSubscriptionNotFound
	}
	err = updateTagsOrFilters(&meta, oldName, newName, k)
	if err != nil {
		return err
	}
	r.writeMetaLocked(chatID, url, meta)
	return nil
}

func updateTagsOrFilters(meta *subscriptionMeta, oldName, newName, kind string) error {
	if kind == kindTag {
		if stringSliceContains(meta.Tags, newName) {
			return pkgerror.ErrSubscriptionTagAlreadyExists
		}
		next, found := removeFirstString(meta.Tags, oldName)
		if !found {
			return pkgerror.ErrSubscriptionTagNotFound
		}
		next = append(next, newName)
		meta.Tags = next
		return nil
	}
	if stringSliceContains(meta.Filters, newName) {
		return pkgerror.ErrSubscriptionTagAlreadyExists
	}
	next, found := removeFirstString(meta.Filters, oldName)
	if !found {
		return pkgerror.ErrSubscriptionTagNotFound
	}
	next = append(next, newName)
	meta.Filters = next
	return nil
}

func (r *MemoryLinkRepository) Delete(ctx context.Context, chatID domain.ChatID, url domain.URL, name, kind string) error {
	k, err := memoryNormalizeKind(kind)
	if err != nil {
		return err
	}
	defer r.withLock(ctx)()
	meta, ok := r.getMetaRLocked(chatID, url)
	if !ok {
		return pkgerror.ErrSubscriptionNotFound
	}
	if k == kindTag {
		next, found := removeFirstString(meta.Tags, name)
		if !found {
			return pkgerror.ErrSubscriptionTagNotFound
		}
		meta.Tags = next
	} else {
		next, found := removeFirstString(meta.Filters, name)
		if !found {
			return pkgerror.ErrSubscriptionTagNotFound
		}
		meta.Filters = next
	}
	r.writeMetaLocked(chatID, url, meta)
	return nil
}

func (r *MemoryLinkRepository) BulkInsertForSubscription(ctx context.Context, chatID domain.ChatID, linkID int64, tags []string, filters []string) error {
	if len(tags) == 0 && len(filters) == 0 {
		return nil
	}
	defer r.withLock(ctx)()
	var url domain.URL
	for u, l := range r.links {
		if l.ID == linkID {
			url = u
			break
		}
	}
	if url == "" {
		return pkgerror.ErrSubscriptionNotFound
	}
	if !r.hasSubscription(chatID, url) {
		return pkgerror.ErrSubscriptionNotFound
	}
	meta := r.subsByChat[chatID][url]
	for _, t := range tags {
		if !stringSliceContains(meta.Tags, t) {
			meta.Tags = append(meta.Tags, t)
		}
	}
	for _, f := range filters {
		if !stringSliceContains(meta.Filters, f) {
			meta.Filters = append(meta.Filters, f)
		}
	}
	r.writeMetaLocked(chatID, url, meta)
	return nil
}

func (r *MemoryLinkRepository) withRLock(ctx context.Context) func() {
	if utils.InMemoryTx(ctx) {
		return func() {}
	}
	r.mu.RLock()
	return func() { r.mu.RUnlock() }
}

func (r *MemoryLinkRepository) withLock(ctx context.Context) func() {
	if utils.InMemoryTx(ctx) {
		return func() {}
	}
	r.mu.Lock()
	return func() { r.mu.Unlock() }
}

func (r *MemoryLinkRepository) hasSubscription(chatID domain.ChatID, url domain.URL) bool {
	byChat, exists := r.subsByChat[chatID]
	if !exists {
		return false
	}
	_, exists = byChat[url]
	return exists
}

func (r *MemoryLinkRepository) ensureMaps(chatID domain.ChatID, url domain.URL) {
	if _, exists := r.subsByChat[chatID]; !exists {
		r.subsByChat[chatID] = make(map[domain.URL]subscriptionMeta)
	}
	if _, exists := r.subsByURL[url]; !exists {
		r.subsByURL[url] = make(map[domain.ChatID]subscriptionMeta)
	}
}

func (r *MemoryLinkRepository) getMetaRLocked(chatID domain.ChatID, url domain.URL) (subscriptionMeta, bool) {
	byChat, ok := r.subsByChat[chatID]
	if !ok {
		return subscriptionMeta{}, false
	}
	meta, ok := byChat[url]
	return meta, ok
}

func (r *MemoryLinkRepository) writeMetaLocked(chatID domain.ChatID, url domain.URL, meta subscriptionMeta) {
	r.subsByChat[chatID][url] = meta
	r.subsByURL[url][chatID] = meta
}

var _ domain.LinkRepository = (*MemoryLinkRepository)(nil)
var _ domain.SubscriptionRepository = (*MemoryLinkRepository)(nil)
var _ domain.SubscriptionTagRepository = (*MemoryLinkRepository)(nil)
