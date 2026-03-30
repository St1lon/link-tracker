package usecase

import (
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	clientmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/port/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	domainmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain/mocks"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

// newUseCaseMocks создаёт три мока и готовый ScrapperUseCase.
// logger пишет только ERROR, чтобы не засорять вывод тестов.
func newUseCaseMocks(t *testing.T) (
	*domainmocks.LinkRepository,
	*domainmocks.ChatRepository,
	*clientmocks.BotNotifier,
	*ScrapperUseCase,
) {
	t.Helper()
	links := domainmocks.NewLinkRepository(t)
	chats := domainmocks.NewChatRepository(t)
	bot := clientmocks.NewBotNotifier(t)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	uc := NewScrapperUseCase(links, chats, bot, logger)
	return links, chats, bot, uc
}

// ─────────────────────────────────────────────────────────────────
// RegisterChat
// ─────────────────────────────────────────────────────────────────

func TestRegisterChat_Success(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().Register(domain.ChatId(1)).Return(nil).Once()

	require.NoError(t, uc.RegisterChat(1))
}

func TestRegisterChat_RepoError(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().Register(domain.ChatId(1)).Return(pkgerror.New("Register", "already exists")).Once()

	require.Error(t, uc.RegisterChat(1))
}

// ─────────────────────────────────────────────────────────────────
// UnregisterChat
// ─────────────────────────────────────────────────────────────────

func TestUnregisterChat_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(99)).Return(false).Once()

	require.Error(t, uc.UnregisterChat(99))
}

func TestUnregisterChat_Success_NoLinks(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(2)

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	// Нет ссылок — Remove не вызывается
	links.On("GetByChatID", chatID).Return([]*domain.TrackedLink{}).Once()
	chats.EXPECT().Unregister(chatID).Return(nil).Once()

	require.NoError(t, uc.UnregisterChat(chatID))
}

func TestUnregisterChat_RemovesAllLinks(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(3)
	link1 := &domain.TrackedLink{URL: "https://github.com/user/repo"}
	link2 := &domain.TrackedLink{URL: "https://stackoverflow.com/questions/1"}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("GetByChatID", chatID).Return([]*domain.TrackedLink{link1, link2}).Once()
	links.On("Remove", chatID, mock.MatchedBy(func(l *domain.Link) bool { return l.URL == link1.URL })).Return(nil).Once()
	links.On("Remove", chatID, mock.MatchedBy(func(l *domain.Link) bool { return l.URL == link2.URL })).Return(nil).Once()
	chats.EXPECT().Unregister(chatID).Return(nil).Once()

	require.NoError(t, uc.UnregisterChat(chatID))
}

// ─────────────────────────────────────────────────────────────────
// AddLink
// ─────────────────────────────────────────────────────────────────

func TestAddLink_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(false).Once()

	_, err := uc.AddLink(1, "https://github.com/user/repo", nil)
	require.Error(t, err)
}

func TestAddLink_InvalidURL(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(true).Once()

	// domain.NewURL отклонит нераспознанный домен
	_, err := uc.AddLink(1, "not-a-url", nil)
	require.Error(t, err)
}

func TestAddLink_GithubLink_UsesFilters(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	labels := []string{"bug", "enhancement"}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	// Для github метки должны попасть в Filters, Tags — пустые
	links.On("Add", chatID,
		mock.MatchedBy(func(l *domain.Link) bool { return l.URL.IsGitHub() }),
		mock.MatchedBy(func(s *domain.Subscription) bool { return len(s.Tags) == 0 && len(s.Filters) == 2 }),
	).Return(nil).Once()

	result, err := uc.AddLink(chatID, "https://github.com/user/repo", labels)
	require.NoError(t, err)
	assert.Equal(t, labels, result.Filters)
	assert.Empty(t, result.Tags)
}

func TestAddLink_StackOverflowLink_UsesTags(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	labels := []string{"go", "concurrency"}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	// Для stackoverflow метки должны попасть в Tags, Filters — пустые
	links.On("Add", chatID,
		mock.MatchedBy(func(l *domain.Link) bool { return l.URL.IsStackOverflow() }),
		mock.MatchedBy(func(s *domain.Subscription) bool { return len(s.Filters) == 0 && len(s.Tags) == 2 }),
	).Return(nil).Once()

	result, err := uc.AddLink(chatID, "https://stackoverflow.com/questions/123", labels)
	require.NoError(t, err)
	assert.Equal(t, labels, result.Tags)
	assert.Empty(t, result.Filters)
}

func TestAddLink_AlreadyExists(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("Add", chatID, mock.Anything, mock.Anything).Return(pkgerror.ErrAddLinkAlreadyExists).Once()

	_, err := uc.AddLink(chatID, "https://github.com/user/repo", nil)
	require.ErrorIs(t, err, pkgerror.ErrAddLinkAlreadyExists)
}

// ─────────────────────────────────────────────────────────────────
// RemoveLink
// ─────────────────────────────────────────────────────────────────

func TestRemoveLink_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(false).Once()

	_, err := uc.RemoveLink(1, "https://github.com/user/repo")
	require.Error(t, err)
}

func TestRemoveLink_InvalidURL(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(true).Once()

	_, err := uc.RemoveLink(1, "://bad-url")
	require.Error(t, err)
}

func TestRemoveLink_NotTracked(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("Remove", chatID, mock.Anything).Return(pkgerror.New("Remove", "link not found")).Once()

	_, err := uc.RemoveLink(chatID, "https://github.com/user/repo")
	require.Error(t, err)
}

func TestRemoveLink_Success(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	const rawURL = "https://github.com/user/repo"

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("Remove", chatID, mock.Anything).Return(nil).Once()

	result, err := uc.RemoveLink(chatID, rawURL)
	require.NoError(t, err)
	assert.Equal(t, domain.URL(rawURL), result.URL)
}

// ─────────────────────────────────────────────────────────────────
// GetLinks
// ─────────────────────────────────────────────────────────────────

func TestGetLinks_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(false).Once()

	_, err := uc.GetLinks(1)
	require.Error(t, err)
}

func TestGetLinks_Success(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	expected := []*domain.TrackedLink{
		{URL: "https://github.com/user/repo"},
		{URL: "https://stackoverflow.com/questions/42"},
	}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("GetByChatID", chatID).Return(expected).Once()

	result, err := uc.GetLinks(chatID)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinks_Empty(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("GetByChatID", chatID).Return([]*domain.TrackedLink{}).Once()

	result, err := uc.GetLinks(chatID)
	require.NoError(t, err)
	assert.Empty(t, result)
}

// ─────────────────────────────────────────────────────────────────
// GetLinksByLabel
// ─────────────────────────────────────────────────────────────────

func TestGetLinksByLabel_ChatNotFound(t *testing.T) {
	t.Parallel()
	_, chats, _, uc := newUseCaseMocks(t)

	chats.EXPECT().IsExists(domain.ChatId(1)).Return(false).Once()

	_, err := uc.GetLinksByLabel(1, "go")
	require.Error(t, err)
}

func TestGetLinksByLabel_ByTag(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	expected := []*domain.TrackedLink{
		{URL: "https://stackoverflow.com/questions/5", Tags: []string{"go"}},
	}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	// GetByOptions ищет И в Tags, И в Filters — это задача репозитория
	links.On("GetByOptions", chatID, "go").Return(expected).Once()

	result, err := uc.GetLinksByLabel(chatID, "go")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinksByLabel_ByFilter(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)
	expected := []*domain.TrackedLink{
		{URL: "https://github.com/user/repo", Filters: []string{"bug"}},
	}

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("GetByOptions", chatID, "bug").Return(expected).Once()

	result, err := uc.GetLinksByLabel(chatID, "bug")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetLinksByLabel_NoMatches(t *testing.T) {
	t.Parallel()
	links, chats, _, uc := newUseCaseMocks(t)

	const chatID = domain.ChatId(1)

	chats.EXPECT().IsExists(chatID).Return(true).Once()
	links.On("GetByOptions", chatID, "nonexistent").Return([]*domain.TrackedLink{}).Once()

	result, err := uc.GetLinksByLabel(chatID, "nonexistent")
	require.NoError(t, err)
	assert.Empty(t, result)
}
