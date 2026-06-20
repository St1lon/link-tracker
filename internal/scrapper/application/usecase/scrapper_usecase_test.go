package usecase

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/cache/linklist"
	clientmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port/mocks"
	registerchatusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/register"
	unregisterchatusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/chat/unregister"
	addlinkusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/add"
	getlinksusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/get"
	getbylabelusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/getbylabel"
	removelinkusecase "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecase/link/remove"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	domainmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain/mocks"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type testUseCases struct {
	registerChatUC   *registerchatusecase.Usecase
	unregisterChatUC *unregisterchatusecase.Usecase
	addLinkUC        *addlinkusecase.Usecase
	removeLinkUC     *removelinkusecase.Usecase
	getLinksUC       *getlinksusecase.Usecase
	getByLabelUC     *getbylabelusecase.Usecase
}

func (u *testUseCases) RegisterChat(ctx context.Context, chatID domain.ChatID) error {
	return u.registerChatUC.Execute(ctx, &registerchatusecase.Request{ChatID: chatID})
}

func (u *testUseCases) UnregisterChat(ctx context.Context, chatID domain.ChatID) error {
	return u.unregisterChatUC.Execute(ctx, &unregisterchatusecase.Request{ChatID: chatID})
}

func (u *testUseCases) AddLink(ctx context.Context, chatID domain.ChatID, rawURL string, labels []string) (*domain.TrackedLink, error) {
	return u.addLinkUC.Execute(ctx, &addlinkusecase.Request{ChatID: chatID, RawURL: rawURL, Labels: labels})
}

func (u *testUseCases) RemoveLink(ctx context.Context, chatID domain.ChatID, rawURL string) (*domain.TrackedLink, error) {
	return u.removeLinkUC.Execute(ctx, &removelinkusecase.Request{ChatID: chatID, RawURL: rawURL})
}

func (u *testUseCases) GetLinks(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	return u.getLinksUC.Execute(ctx, &getlinksusecase.Request{ChatID: chatID})
}

func (u *testUseCases) GetLinksByLabel(ctx context.Context, chatID domain.ChatID, label string) ([]*domain.TrackedLink, error) {
	return u.getByLabelUC.Execute(ctx, &getbylabelusecase.Request{ChatID: chatID, Label: label})
}

type passthroughTx struct{}

func (passthroughTx) Run(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type noopSubscriptionTags struct{}

func (noopSubscriptionTags) ListByChatAndURL(_ context.Context, _ domain.ChatID, _ domain.URL) ([]domain.SubscriptionTag, error) {
	return nil, nil
}
func (noopSubscriptionTags) Create(_ context.Context, _ domain.ChatID, _ domain.URL, _, _ string) error {
	return nil
}
func (noopSubscriptionTags) Update(_ context.Context, _ domain.ChatID, _ domain.URL, _, _, _ string) error {
	return nil
}
func (noopSubscriptionTags) Delete(_ context.Context, _ domain.ChatID, _ domain.URL, _, _ string) error {
	return nil
}
func (noopSubscriptionTags) BulkInsertForSubscription(_ context.Context, _ domain.ChatID, _ int64, _ []string, _ []string) error {
	return nil
}

var _ domain.SubscriptionTagRepository = noopSubscriptionTags{}

type noopLinkListCache struct{}

func (noopLinkListCache) Get(context.Context, string) ([]byte, error) {
	return nil, errors.New("cache miss")
}
func (noopLinkListCache) Set(context.Context, string, []byte, time.Duration) error { return nil }
func (noopLinkListCache) Delete(context.Context, string) error                     { return nil }

func newUseCaseMocks(t *testing.T) (
	*domainmocks.LinkRepository,
	*domainmocks.SubscriptionRepository,
	*domainmocks.ChatRepository,
	*clientmocks.BotNotifier,
	*testUseCases,
) {
	t.Helper()
	links := domainmocks.NewLinkRepository(t)
	subs := domainmocks.NewSubscriptionRepository(t)
	chats := domainmocks.NewChatRepository(t)
	bot := clientmocks.NewBotNotifier(t)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	cache := noopLinkListCache{}
	registerChatUC := registerchatusecase.NewUsecase(chats, logger)
	unregisterChatUC := unregisterchatusecase.NewUsecase(links, subs, chats, cache, passthroughTx{}, logger)
	addLinkUC := addlinkusecase.NewUsecase(links, subs, chats, noopSubscriptionTags{}, cache, passthroughTx{}, logger)
	removeLinkUC := removelinkusecase.NewUsecase(links, subs, chats, cache, passthroughTx{}, logger)
	getLinksUC := getlinksusecase.NewUsecase(links, chats, linklist.NewCache(cache), time.Minute)
	getByLabelUC := getbylabelusecase.NewUsecase(links, chats)
	uc := &testUseCases{registerChatUC: registerChatUC, unregisterChatUC: unregisterChatUC, addLinkUC: addLinkUC, removeLinkUC: removeLinkUC, getLinksUC: getLinksUC, getByLabelUC: getByLabelUC}
	return links, subs, chats, bot, uc
}

func TestRegisterChat_Success(t *testing.T) {
	t.Parallel()
	_, _, chats, bot, uc := newUseCaseMocks(t)

	chats.On("Register", mock.Anything, domain.ChatID(1)).Return(nil).Once()

	require.NoError(t, uc.RegisterChat(t.Context(), 1))
	assert.NotNil(t, bot)
}

func TestRegisterChat_RepoError(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("Register", mock.Anything, domain.ChatID(1)).Return(pkgerror.New("Register", "already exists")).Once()

	require.Error(t, uc.RegisterChat(t.Context(), 1))
}

func TestUnregisterChat_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(99)).Return(false).Once()

	require.Error(t, uc.UnregisterChat(t.Context(), 99))
}

func TestUnregisterChat_Success_NoLinks(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(2)

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByChatID", mock.Anything, chatID).Return([]*domain.TrackedLink{}, nil).Once()
	chats.On("Unregister", mock.Anything, chatID).Return(nil).Once()

	require.NoError(t, uc.UnregisterChat(t.Context(), chatID))
}

func TestUnregisterChat_RemovesAllLinks(t *testing.T) {
	t.Parallel()
	links, subs, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(3)
	link1 := &domain.TrackedLink{URL: "https://github.com/user/repo"}
	link2 := &domain.TrackedLink{URL: "https://stackoverflow.com/questions/1"}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByChatID", mock.Anything, chatID).Return([]*domain.TrackedLink{link1, link2}, nil).Once()

	links.On("GetIDByURL", mock.Anything, link1.URL).Return(int64(10), nil).Once()
	subs.On("DeleteByChatAndLink", mock.Anything, chatID, int64(10)).Return(true, nil).Once()
	subs.On("CountByLinkID", mock.Anything, int64(10)).Return(int64(0), nil).Once()
	links.On("DeleteByID", mock.Anything, int64(10)).Return(nil).Once()

	links.On("GetIDByURL", mock.Anything, link2.URL).Return(int64(11), nil).Once()
	subs.On("DeleteByChatAndLink", mock.Anything, chatID, int64(11)).Return(true, nil).Once()
	subs.On("CountByLinkID", mock.Anything, int64(11)).Return(int64(0), nil).Once()
	links.On("DeleteByID", mock.Anything, int64(11)).Return(nil).Once()

	chats.On("Unregister", mock.Anything, chatID).Return(nil).Once()

	require.NoError(t, uc.UnregisterChat(t.Context(), chatID))
}

func TestAddLink_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(false).Once()

	_, err := uc.AddLink(t.Context(), 1, "https://github.com/user/repo", nil)
	require.Error(t, err)
}

func TestAddLink_InvalidURL(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(true).Once()

	_, err := uc.AddLink(t.Context(), 1, "not-a-url", nil)
	require.Error(t, err)
}

func TestAddLink_GithubLink_UsesFilters(t *testing.T) {
	t.Parallel()
	links, subs, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	labels := []string{"bug", "enhancement"}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("UpsertURL", mock.Anything, mock.MatchedBy(func(u domain.URL) bool { return u.IsGitHub() })).Return(int64(5), nil).Once()
	subs.On("Insert", mock.Anything, chatID, int64(5)).Return(int64(1), nil).Once()

	result, err := uc.AddLink(t.Context(), chatID, "https://github.com/user/repo", labels)
	require.NoError(t, err)
	assert.Equal(t, labels, result.Filters)
	assert.Empty(t, result.Tags)
}

func TestAddLink_StackOverflowLink_UsesTags(t *testing.T) {
	t.Parallel()
	links, subs, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	labels := []string{"go", "concurrency"}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("UpsertURL", mock.Anything, mock.MatchedBy(func(u domain.URL) bool { return u.IsStackOverflow() })).Return(int64(6), nil).Once()
	subs.On("Insert", mock.Anything, chatID, int64(6)).Return(int64(1), nil).Once()

	result, err := uc.AddLink(t.Context(), chatID, "https://stackoverflow.com/questions/123", labels)
	require.NoError(t, err)
	assert.Equal(t, labels, result.Tags)
	assert.Empty(t, result.Filters)
}

func TestAddLink_AlreadyExists(t *testing.T) {
	t.Parallel()
	links, subs, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("UpsertURL", mock.Anything, mock.Anything).Return(int64(1), nil).Once()
	subs.On("Insert", mock.Anything, mock.Anything, mock.Anything).Return(int64(0), pkgerror.ErrAddLinkAlreadyExists).Once()

	_, err := uc.AddLink(t.Context(), chatID, "https://github.com/user/repo", nil)
	require.ErrorIs(t, err, pkgerror.ErrAddLinkAlreadyExists)
}

func TestRemoveLink_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(false).Once()

	_, err := uc.RemoveLink(t.Context(), 1, "https://github.com/user/repo")
	require.Error(t, err)
}

func TestRemoveLink_InvalidURL(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(true).Once()

	_, err := uc.RemoveLink(t.Context(), 1, "://bad-url")
	require.Error(t, err)
}

func TestRemoveLink_NotTracked(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetIDByURL", mock.Anything, mock.Anything).Return(int64(0), pkgerror.ErrLinkNotFound).Once()

	_, err := uc.RemoveLink(t.Context(), chatID, "https://github.com/user/repo")
	require.Error(t, err)
}

func TestRemoveLink_Success(t *testing.T) {
	t.Parallel()
	links, subs, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	const rawURL = "https://github.com/user/repo"

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetIDByURL", mock.Anything, domain.URL(rawURL)).Return(int64(7), nil).Once()
	subs.On("DeleteByChatAndLink", mock.Anything, chatID, int64(7)).Return(true, nil).Once()
	subs.On("CountByLinkID", mock.Anything, int64(7)).Return(int64(0), nil).Once()
	links.On("DeleteByID", mock.Anything, int64(7)).Return(nil).Once()

	result, err := uc.RemoveLink(t.Context(), chatID, rawURL)
	require.NoError(t, err)
	assert.Equal(t, domain.URL(rawURL), result.URL)
}

func TestGetLinks_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(false).Once()

	_, err := uc.GetLinks(t.Context(), 1)
	require.Error(t, err)
}

func TestGetLinks_Success(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	expected := []*domain.TrackedLink{
		{URL: "https://github.com/user/repo"},
		{URL: "https://stackoverflow.com/questions/42"},
	}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByChatID", mock.Anything, chatID).Return(expected, nil).Once()

	result, err := uc.GetLinks(t.Context(), chatID)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinks_Empty(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByChatID", mock.Anything, chatID).Return([]*domain.TrackedLink{}, nil).Once()

	result, err := uc.GetLinks(t.Context(), chatID)
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestGetLinksByLabel_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, _, chats, _, uc := newUseCaseMocks(t)

	chats.On("IsExists", mock.Anything, domain.ChatID(1)).Return(false).Once()

	_, err := uc.GetLinksByLabel(t.Context(), 1, "go")
	require.Error(t, err)
}

func TestGetLinksByLabel_ByTag(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	expected := []*domain.TrackedLink{
		{URL: "https://stackoverflow.com/questions/5", Tags: []string{"go"}},
	}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByOptions", mock.Anything, chatID, "go").Return(expected, nil).Once()

	result, err := uc.GetLinksByLabel(t.Context(), chatID, "go")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinksByLabel_ByFilter(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)
	expected := []*domain.TrackedLink{
		{URL: "https://github.com/user/repo", Filters: []string{"bug"}},
	}

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByOptions", mock.Anything, chatID, "bug").Return(expected, nil).Once()

	result, err := uc.GetLinksByLabel(t.Context(), chatID, "bug")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinksByLabel_NoMatches(t *testing.T) {
	t.Parallel()
	links, _, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatID(1)

	chats.On("IsExists", mock.Anything, chatID).Return(true).Once()
	links.On("GetByOptions", mock.Anything, chatID, "nonexistent").Return([]*domain.TrackedLink{}, nil).Once()

	result, err := uc.GetLinksByLabel(t.Context(), chatID, "nonexistent")
	require.NoError(t, err)
	assert.Empty(t, result)
}
