package usecase

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestHandleUntrack_Success(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(30)
	const rawURL = "https://github.com/user/repo"

	sender.EXPECT().Send(chatID, containsAll("удалить")).Return(nil).Once()
	scrapper.EXPECT().RemoveLink(mock.Anything, chatID, rawURL).Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("удалена", rawURL)).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
}

func TestHandleUntrack_LinkNotFound(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(31)
	const rawURL = "https://github.com/no/such"

	sender.EXPECT().Send(chatID, containsAll("удалить")).Return(nil).Once()
	scrapper.EXPECT().
		RemoveLink(mock.Anything, chatID, rawURL).
		Return(nil, pkgerrors.New("removing link", "link doesnt exist")).
		Once()
	sender.EXPECT().Send(chatID, containsAll("Не удалось удалить")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, rawURL))
}

func TestHandleUntrack_TrimsWhitespace(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(32)
	const rawURL = "https://github.com/user/repo"

	sender.EXPECT().Send(chatID, containsAll("удалить")).Return(nil).Once()
	scrapper.EXPECT().RemoveLink(mock.Anything, chatID, rawURL).Return(nil, nil).Once()
	sender.EXPECT().Send(chatID, containsAll("удалена")).Return(nil).Once()

	require.NoError(t, uc.HandleCommand(t.Context(), domain.CommandUntrack, chatID, 0, ""))
	require.NoError(t, uc.HandleMessage(t.Context(), chatID, "  "+rawURL+"  "))
}
