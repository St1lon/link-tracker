package repository_link

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func addLink(t *testing.T, repo *MemoryLinkRepository, chatID domain.ChatId, rawURL string, tags, filters []string) {
	t.Helper()
	err := repo.Add(chatID, &domain.Link{URL: domain.URL(rawURL)}, &domain.Subscription{Tags: tags, Filters: filters})
	require.NoError(t, err)
}

func TestMemoryLinkRepository_SameURLDifferentChats_StoresLabelsPerSubscription(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	chat1 := repo.GetByChatID(1)
	chat2 := repo.GetByChatID(2)
	require.Len(t, chat1, 1)
	require.Len(t, chat2, 1)

	assert.Equal(t, []string{"work"}, chat1[0].Filters)
	assert.Equal(t, []string{"study"}, chat2[0].Filters)

	all := repo.GetAll()
	require.Len(t, all, 1)
	subs := repo.GetSubscribers(domain.URL(url))
	assert.ElementsMatch(t, []domain.ChatId{1, 2}, subs)
}

func TestMemoryLinkRepository_GetByOptions_UsesChatScopedLabels(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()

	addLink(t, repo, 1, "https://stackoverflow.com/questions/1", []string{"go"}, nil)
	addLink(t, repo, 2, "https://stackoverflow.com/questions/1", []string{"python"}, nil)

	chat1Go := repo.GetByOptions(1, "go")
	require.Len(t, chat1Go, 1)
	assert.Equal(t, domain.URL("https://stackoverflow.com/questions/1"), chat1Go[0].URL)

	chat2Go := repo.GetByOptions(2, "go")
	assert.Empty(t, chat2Go)
}

func TestMemoryLinkRepository_Remove_RemovesOnlyChatSubscription(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	err := repo.Remove(1, &domain.Link{URL: domain.URL(url)})
	require.NoError(t, err)

	assert.Empty(t, repo.GetByChatID(1))
	chat2 := repo.GetByChatID(2)
	require.Len(t, chat2, 1)
	assert.Equal(t, []string{"study"}, chat2[0].Filters)

	all := repo.GetAll()
	require.Len(t, all, 1)
	subs := repo.GetSubscribers(domain.URL(url))
	assert.Equal(t, []domain.ChatId{2}, subs)
}

func TestMemoryLinkRepository_Add_DuplicateForSameChat(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	err := repo.Add(1, &domain.Link{URL: domain.URL(url)}, &domain.Subscription{Filters: []string{"other"}})
	require.Error(t, err)
	assert.ErrorIs(t, err, pkgerror.ErrAddLinkAlreadyExists)
}

func TestMemoryLinkRepository_GetSubscribers(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	subs := repo.GetSubscribers(domain.URL(url))
	assert.ElementsMatch(t, []domain.ChatId{1, 2}, subs)
}
