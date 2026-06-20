package linklist

import (
	"context"
	"encoding/json"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

type Cache struct {
	repo port.CacheRepository
}

func NewCache(repo port.CacheRepository) *Cache {
	return &Cache{repo: repo}
}

func (c *Cache) Get(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	if c.repo == nil {
		return nil, nil
	}
	key := Key(chatID)
	body, err := c.repo.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	var cached scrapperapi.ListLinksResponse
	err = json.Unmarshal(body, &cached)
	if err != nil {
		return nil, err
	}
	return listResponseToTracked(&cached)
}

func (c *Cache) Set(ctx context.Context, chatID domain.ChatID, links []*domain.TrackedLink, ttl time.Duration) error {
	if c.repo == nil {
		return nil
	}
	key := Key(chatID)
	apiBody := buildListLinksResponse(links)
	body, err := json.Marshal(&apiBody)
	if err != nil {
		return err
	}
	return c.repo.Set(ctx, key, body, ttl)
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	if c.repo == nil {
		return nil
	}
	return c.repo.Delete(ctx, key)
}

func buildListLinksResponse(links []*domain.TrackedLink) scrapperapi.ListLinksResponse {
	resp := scrapperapi.ListLinksResponse{Links: make([]scrapperapi.LinkResponse, 0, len(links))}
	for _, l := range links {
		if l == nil {
			continue
		}
		resp.Links = append(resp.Links, scrapperapi.LinkResponse{
			ID:      l.ID,
			URL:     string(l.URL),
			Tags:    append([]string(nil), l.Tags...),
			Filters: append([]string(nil), l.Filters...),
		})
	}
	resp.Size = int32(len(resp.Links))
	return resp
}

func listResponseToTracked(resp *scrapperapi.ListLinksResponse) ([]*domain.TrackedLink, error) {
	out := make([]*domain.TrackedLink, 0, len(resp.Links))
	for i := range resp.Links {
		lr := resp.Links[i]
		u, err := domain.NewURL(lr.URL)
		if err != nil {
			return nil, err
		}
		out = append(out, &domain.TrackedLink{
			ID:      lr.ID,
			URL:     u,
			Tags:    lr.Tags,
			Filters: lr.Filters,
		})
	}
	return out, nil
}
