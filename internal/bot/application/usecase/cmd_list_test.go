package usecase

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestHandleList_GetLinksError(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(20)

	scrapper.EXPECT().
		GetLinks(mock.Anything, chatID).
		Return(nil, pkgerrors.New("GetLinks", "storage error")).
		Once()
	sender.EXPECT().
		Send(chatID, containsAll("Не удалось получить список")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, ""))
}

func TestHandleList_WithTag_Error(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(25)

	scrapper.EXPECT().
		GetLinks(mock.Anything, chatID).
		Return(nil, pkgerrors.New("GetLinks", "storage error")).
		Once()
	sender.EXPECT().
		Send(chatID, containsAll("Не удалось получить список")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, "go"))
}

func TestHandleList_WithLinks_NoTag(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(21)

	links := []port.LinkResponse{
		{URL: "https://github.com/a/b", Tags: []string{"go", "backend"}},
		{URL: "https://stackoverflow.com/questions/1", Tags: nil},
	}

	scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(links, nil).Once()
	sender.EXPECT().
		Send(chatID, containsAll("github.com/a/b", "stackoverflow.com", "go", "backend")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, ""))
}

func TestHandleList_TagFilter_Found(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(22)

	allLinks := []port.LinkResponse{
		{URL: "https://github.com/a/b", Tags: []string{"backend"}},
		{URL: "https://github.com/x/y", Tags: []string{"frontend"}},
	}

	scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(allLinks, nil).Once()
	sender.EXPECT().
		Send(chatID, containsAll("github.com/a/b", "backend")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, "backend"))
}

func TestHandleList_TagFilter_NotFound(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(23)

	allLinks := []port.LinkResponse{
		{URL: "https://github.com/a/b", Tags: []string{"go"}},
	}
	scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(allLinks, nil).Once()
	sender.EXPECT().
		Send(chatID, containsAll("Нет отслеживаемых", "python")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, "python"))
}

func TestHandleList_FilterLabel_Found(t *testing.T) {
	t.Parallel()

	sender, scrapper, uc := newMocks(t)

	const chatID = int64(24)

	links := []port.LinkResponse{
		{URL: "https://github.com/golang/go", Filters: []string{"bug"}},
	}

	scrapper.EXPECT().GetLinks(mock.Anything, chatID).Return(links, nil).Once()
	sender.EXPECT().
		Send(chatID, containsAll("github.com/golang/go", "bug")).
		Return(nil).Once()

	require.NoError(t, uc.HandleList(t.Context(), chatID, "bug"))
}
