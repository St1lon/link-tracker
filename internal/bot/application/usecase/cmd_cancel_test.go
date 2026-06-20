package usecase

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestHandleCancel_Idle(t *testing.T) {
	t.Parallel()

	sender, _, uc := newMocks(t)

	sender.EXPECT().
		Send(int64(1), containsAll("Нет активного действия")).
		Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandCancel, 1, 0, ""))
}

func TestHandleCancel_UntrackWaiting_CancelsDialog(t *testing.T) {
	t.Parallel()
	sender, _, uc := newMocks(t)

	sender.EXPECT().Send(int64(2), containsAll("удалить")).Return(nil).Once()
	sender.EXPECT().Send(int64(2), containsAll("Действие отменено")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, 2, 0, ""))
	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandCancel, 2, 0, ""))
}

func TestHandleCancel_TrackWaitingTags_LinkAlreadyExists(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(3)
	const rawURL = "https://github.com/user/repo"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 0 })).
		Return(nil, pkgerrors.ErrAddLinkAlreadyExists).
		Once()
	sender.EXPECT().Send(chatID, containsAll("уже отслеживается")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandCancel, chatID, 0, ""))
}

func TestHandleCancel_TrackWaitingTags_AddLinkError(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(4)
	const rawURL = "https://github.com/user/repo"

	scrapper.EXPECT().RegisterChat(mock.Anything, chatID).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("ссылку")).Return(nil).Once()
	sender.EXPECT().Send(chatID, containsAll("теги")).Return(nil).Once()

	scrapper.EXPECT().
		AddLink(mock.Anything, chatID, rawURL, mock.MatchedBy(func(tags []string) bool { return len(tags) == 0 })).
		Return(nil, pkgerrors.New("AddLink", "internal error")).
		Once()
	sender.EXPECT().Send(chatID, containsAll("Не удалось добавить")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandTrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandCancel, chatID, 0, ""))
}
