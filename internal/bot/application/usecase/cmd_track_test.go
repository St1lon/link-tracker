package usecase

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestHandleTrackTags_LinkAlreadyExists(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(10)
	const rawURL = "https://github.com/user/repo"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool {
			return len(tags) == 1 && tags[0] == "go"
		})).
		Return(nil, pkgerrors.ErrAddLinkAlreadyExists).
		Once()
	sender.EXPECT().Send(chatID, containsAll("уже отслеживается")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "go"))
}

func TestHandleTrackTags_AddLinkError(t *testing.T) {
	t.Parallel()
	sender, scrapper, uc := newMocks(t)

	const chatID = int64(11)
	const rawURL = "https://github.com/user/repo"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.Anything).
		Return(nil, pkgerrors.New("AddLink", "server error")).
		Once()
	sender.EXPECT().Send(chatID, containsAll("Не удалось добавить")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "go"))
}

func TestHandleTrackTags_EmptyTagsInput(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(12)
	const rawURL = "https://github.com/user/repo"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 0 })).
		Return(nil, nil).
		Once()
	sender.EXPECT().Send(chatID, containsAll("добавлена", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "   "))
}

func TestHandleTrackTags_InvalidURL(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(13)
	const rawURL = "https://notavalidsite.com/page"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("некорректна")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
}
