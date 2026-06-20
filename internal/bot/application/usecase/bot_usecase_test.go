package usecase

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	portmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	domainmocks "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain/mocks"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func containsAll(phrases ...string) interface{} {
	return mock.MatchedBy(func(text string) bool {
		for _, p := range phrases {
			if !strings.Contains(text, p) {
				return false
			}
		}
		return true
	})
}

func newMocks(t *testing.T) (*domainmocks.MessageSender, *portmocks.ScrapperService, *BotUseCase) {
	t.Helper()
	sender := domainmocks.NewMessageSender(t)
	scrapper := portmocks.NewScrapperService(t)
	uc := NewBotUseCase(sender, scrapper)
	return sender, scrapper, uc
}

func TestBotUseCase_HandleCommand_Start(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name            string
		userName        string
		expectedPhrases []string
		notContains     []string
	}

	tests := []testCase{
		{
			name:            "с именем пользователя",
			userName:        "Иван",
			expectedPhrases: []string{"Добро пожаловать", "Иван", "LinkTracker", "/help"},
		},
		{
			name:            "без имени пользователя",
			userName:        "",
			expectedPhrases: []string{"пользователь", "LinkTracker", "/help"},
			notContains:     []string{"Добро пожаловать, !"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sender, scrapper, uc := newMocks(t)

			scrapper.EXPECT().
				RegisterChat(mock.Anything, int64(12345)).
				Return(nil)

			sender.EXPECT().
				Send(int64(12345), containsAll(tc.expectedPhrases...)).
				Return(nil)

			err := uc.HandleCommand(t.Context(), domain.CommandStart, 12345, 67890, tc.userName)
			require.NoError(t, err)

			for _, phrase := range tc.notContains {
				sender.AssertNotCalled(t, "Send", int64(12345), mock.MatchedBy(func(text string) bool {
					return strings.Contains(text, phrase)
				}))
			}
		})
	}
}

func TestBotUseCase_HandleCommand_Help(t *testing.T) {
	t.Parallel()

	sender, _, uc := newMocks(t)

	sender.EXPECT().
		Send(int64(123), containsAll("/start", "/help", "команд")).
		Return(nil)

	err := uc.HandleCommand(t.Context(), domain.CommandHelp, 123, 456, "TestUser")
	require.NoError(t, err)
}

func TestBotUseCase_HandleCommand_Unknown(t *testing.T) {
	t.Parallel()

	sender, _, uc := newMocks(t)

	sender.EXPECT().
		Send(int64(123), containsAll("Неизвестная команда", "/help")).
		Return(nil)

	err := uc.HandleCommand(t.Context(), "/unknown", 123, 456, "TestUser")
	require.NoError(t, err)
}

func TestBotUseCase_HandleCommand_SendError(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	sendErr := pkgerrors.New("Send", "network error")

	scrapper.EXPECT().
		RegisterChat(mock.Anything, int64(123)).
		Return(nil)

	sender.EXPECT().
		Send(int64(123), mock.Anything).
		Return(sendErr)

	err := uc.HandleCommand(t.Context(), domain.CommandStart, 123, 456, "TestUser")
	require.Error(t, err)

	var opErr pkgerrors.OperationalError
	require.ErrorAs(t, err, &opErr, "ожидали OperationalError")
	if opErr != nil {
		assert.Equal(t, "Send", opErr.GetOp())
	}
}

func TestBotUseCase_HandleCommand_MultipleCalls(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	scrapper.EXPECT().RegisterChat(mock.Anything, int64(123)).Return(nil).Times(2)

	sender.EXPECT().Send(int64(123), mock.Anything).Return(nil).Times(3)

	commands := []domain.Command{
		domain.CommandStart,
		domain.CommandHelp,
		domain.CommandStart,
	}

	for _, cmd := range commands {
		err := uc.HandleCommand(t.Context(), cmd, 123, 456, "User")
		require.NoError(t, err)
	}
}

func TestBotUseCase_HandleCommand_DifferentChatIDs(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	chatIDs := []int64{111, 222, 333}

	for _, chatID := range chatIDs {
		scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
		sender.EXPECT().Send(chatID, mock.Anything).Return(nil).Once()
	}

	for _, chatID := range chatIDs {
		err := uc.HandleCommand(t.Context(), domain.CommandStart, chatID, 456, "User")
		require.NoError(t, err)
	}
}

func TestBotUseCase_Track_FullFlow(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(42)
	const rawURL = "https://github.com/user/repo"
	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()

	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool {
			return len(tags) == 2 && tags[0] == "go" && tags[1] == "работа"
		})).
		Return(nil, nil).
		Once()
	sender.EXPECT().Send(chatID, containsAll("добавлена", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "go, работа"))
}

func TestBotUseCase_Track_CancelOnTags_AddsWithoutTags(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(55)
	const rawURL = "https://stackoverflow.com/questions/1"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 0 })).
		Return(nil, nil).
		Once()
	sender.EXPECT().Send(chatID, containsAll("без тегов")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandCancel, chatID, 1, "user"))
}

func TestBotUseCase_Untrack_Success(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(77)
	const rawURL = "https://github.com/user/repo"

	sender.EXPECT().Send(chatID, containsAll("удалить")).Return(nil).Once()

	scrapper.EXPECT().
		RemoveLink(mock.Anything, chatID, rawURL).
		Return(nil, nil).
		Once()
	sender.EXPECT().Send(chatID, containsAll("удалена", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
}

func TestBotUseCase_Untrack_LinkNotFound(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(88)
	const rawURL = "https://github.com/no/such"

	sender.EXPECT().Send(chatID, containsAll("удалить")).Return(nil).Once()

	scrapper.EXPECT().
		RemoveLink(mock.Anything, chatID, rawURL).
		Return(nil, pkgerrors.New("removing link", "link doesnt exist")).
		Once()
	sender.EXPECT().
		Send(chatID, containsAll("Не удалось удалить")).
		Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
}

func TestBotUseCase_HandleList_Empty(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(99)

	scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("нет отслеживаемых")).Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, ""))
}

func TestBotUseCase_HandleList_FilterByTag(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name            string
		tag             string
		links           []string
		listContains    []string
		listNotContains []string
	}

	tests := []testCase{
		{
			name:            "тег совпадает",
			tag:             "go",
			links:           []string{"https://github.com/a/b"},
			listContains:    []string{"github.com/a/b"},
			listNotContains: []string{"нет отслеживаемых"},
		},
		{
			name:            "тег не совпадает",
			tag:             "python",
			links:           []string{},
			listContains:    []string{"Нет отслеживаемых", "python"},
			listNotContains: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sender, scrapper, uc := newMocks(t)
			const chatID = int64(100)

			var portLinks []port.LinkResponse
			for _, u := range tc.links {
				portLinks = append(portLinks, port.LinkResponse{URL: u, Tags: []string{"go"}})
			}

			scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(portLinks, nil).Once()
			sender.EXPECT().
				Send(chatID, containsAll(tc.listContains...)).
				Return(nil).Once()

			require.NoError(t, uc.HandleList(t.Context(), chatID, tc.tag))

			for _, phrase := range tc.listNotContains {
				sender.AssertNotCalled(t, "Send", chatID, mock.MatchedBy(func(text string) bool {
					return strings.Contains(text, phrase)
				}))
			}
		})
	}
}

func TestBotUseCase_HandleMessage_NoActiveDialog(t *testing.T) {
	t.Parallel()
	_, _, uc := newMocks(t)

	err := uc.HandleMessage(t.Context(), 100, "просто текст")
	require.NoError(t, err)
}

func TestBotUseCase_AddTag_GithubUsesFilterKind(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)
	const chatID = int64(501)
	const rawURL = "https://github.com/user/repo"

	sender.EXPECT().Send(chatID, containsAll("добавить теги")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("Введите теги")).Return(nil).Once()
	scrapper.EXPECT().
		AddTags(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 1 && tags[0] == "bug" }), "filter").
		Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("Теги добавлены", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandAddTag, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "bug"))
}

func TestBotUseCase_AddTag_StackOverflowUsesTagKind(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)
	const chatID = int64(502)
	const rawURL = "https://stackoverflow.com/questions/123"

	sender.EXPECT().Send(chatID, containsAll("добавить теги")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("Введите теги")).Return(nil).Once()
	scrapper.EXPECT().
		AddTags(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 1 && tags[0] == "golang" }), "tag").
		Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("Теги добавлены", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandAddTag, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "golang"))
}

func TestBotUseCase_DelTag_GithubUsesFilterKind(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)
	const chatID = int64(601)
	const rawURL = "https://github.com/user/repo"

	sender.EXPECT().Send(chatID, containsAll("удалить тег")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("Введите имя")).Return(nil).Once()
	scrapper.EXPECT().
		RemoveTags(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 1 && tags[0] == "bug" }), "filter").
		Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("удалены", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandDelTag, chatID, 1, "user"))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "bug"))
}
