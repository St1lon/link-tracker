package repositorysql

import (
	"time"

	"github.com/jackc/pgx/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

const kindFilter = "filter"

// collectTrackedLinks собирает строки из JOIN-запроса (links + subscription_tags) в срез TrackedLink.
// Несколько строк с одинаковым link_id объединяются в один TrackedLink.
func collectTrackedLinks(rows pgx.Rows) []*domain.TrackedLink {
	byID := make(map[int64]*domain.TrackedLink)
	var order []int64

	for rows.Next() {
		var (
			id          int64
			url         string
			lastChecked *time.Time
			lastUpdated *time.Time
			tagName     *string
			tagKind     *string
		)
		if err := rows.Scan(&id, &url, &lastChecked, &lastUpdated, &tagName, &tagKind); err != nil {
			continue
		}

		tl, exists := byID[id]
		if !exists {
			tl = &domain.TrackedLink{ID: id, URL: domain.URL(url)}
			if lastChecked != nil {
				tl.LastChecked = *lastChecked
			}
			if lastUpdated != nil {
				tl.LastUpdated = *lastUpdated
			}
			byID[id] = tl
			order = append(order, id)
		}

		if tagName != nil && tagKind != nil {
			if *tagKind == kindFilter {
				tl.Filters = append(tl.Filters, *tagName)
			} else {
				tl.Tags = append(tl.Tags, *tagName)
			}
		}
	}

	result := make([]*domain.TrackedLink, 0, len(order))
	for _, id := range order {
		result = append(result, byID[id])
	}
	return result
}
