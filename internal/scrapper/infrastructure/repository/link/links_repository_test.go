package repositorylink

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func addLink(t *testing.T, repo *MemoryLinkRepository, chatID domain.ChatID, rawURL string, tags, filters []string) {
	t.Helper()
	ctx := t.Context()
	u := domain.URL(rawURL)
	linkID, err := repo.UpsertURL(ctx, u)
	require.NoError(t, err)
	_, err = repo.Insert(ctx, chatID, linkID)
	require.NoError(t, err)
	err = repo.BulkInsertForSubscription(ctx, chatID, linkID, tags, filters)
	require.NoError(t, err)
}

func TestMemoryLinkRepository_SameURLDifferentChats_StoresLabelsPerSubscription(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	ctx := t.Context()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	chat1, err := repo.GetByChatID(ctx, 1)
	require.NoError(t, err)
	chat2, err := repo.GetByChatID(ctx, 2)
	require.NoError(t, err)
	require.Len(t, chat1, 1)
	require.Len(t, chat2, 1)

	assert.Equal(t, []string{"work"}, chat1[0].Filters)
	assert.Equal(t, []string{"study"}, chat2[0].Filters)

	all, err := repo.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
	subs, err := repo.GetSubscribers(ctx, domain.URL(url))
	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.ChatID{1, 2}, subs)
}

func TestMemoryLinkRepository_GetByOptions_UsesChatScopedLabels(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	ctx := t.Context()

	addLink(t, repo, 1, "https://stackoverflow.com/questions/1", []string{"go"}, nil)
	addLink(t, repo, 2, "https://stackoverflow.com/questions/1", []string{"python"}, nil)

	chat1Go, err := repo.GetByOptions(ctx, 1, "go")
	require.NoError(t, err)
	require.Len(t, chat1Go, 1)
	assert.Equal(t, domain.URL("https://stackoverflow.com/questions/1"), chat1Go[0].URL)

	chat2Go, err := repo.GetByOptions(ctx, 2, "go")
	require.NoError(t, err)
	assert.Empty(t, chat2Go)
}

func TestMemoryLinkRepository_Remove_RemovesOnlyChatSubscription(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	ctx := t.Context()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	linkID, err := repo.GetIDByURL(ctx, domain.URL(url))
	require.NoError(t, err)
	_, err = repo.DeleteByChatAndLink(ctx, 1, linkID)
	require.NoError(t, err)

	empty, err := repo.GetByChatID(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, empty)
	chat2, err := repo.GetByChatID(ctx, 2)
	require.NoError(t, err)
	require.Len(t, chat2, 1)
	assert.Equal(t, []string{"study"}, chat2[0].Filters)

	all, err := repo.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
	subs, err := repo.GetSubscribers(ctx, domain.URL(url))
	require.NoError(t, err)
	assert.Equal(t, []domain.ChatID{2}, subs)
}

func TestMemoryLinkRepository_Add_DuplicateForSameChat(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	ctx := t.Context()
	url := domain.URL("https://github.com/golang/go")

	linkID, err := repo.UpsertURL(ctx, url)
	require.NoError(t, err)
	_, err = repo.Insert(ctx, 1, linkID)
	require.NoError(t, err)
	err = repo.BulkInsertForSubscription(ctx, 1, linkID, nil, []string{"work"})
	require.NoError(t, err)
	_, err = repo.Insert(ctx, 1, linkID)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkgerror.ErrAddLinkAlreadyExists)
}

func TestMemoryLinkRepository_GetSubscribers(t *testing.T) {
	t.Parallel()
	repo := NewMemoryLinkRepository()
	ctx := t.Context()
	url := "https://github.com/golang/go"

	addLink(t, repo, 1, url, nil, []string{"work"})
	addLink(t, repo, 2, url, nil, []string{"study"})

	subs, err := repo.GetSubscribers(ctx, domain.URL(url))
	require.NoError(t, err)
	assert.ElementsMatch(t, []domain.ChatID{1, 2}, subs)
}
