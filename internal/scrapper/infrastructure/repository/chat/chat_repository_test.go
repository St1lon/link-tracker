package repositorychat

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestChatRepositoryRegister(t *testing.T) {
	t.Parallel()

	type TestCase struct {
		name      string
		chatID    domain.ChatID
		rep       *MemoryChatRepository
		wantErrIs error
	}

	testcases := []TestCase{
		{
			name:      "register new chat",
			chatID:    1234,
			rep:       NewMemoryChatRepository(),
			wantErrIs: nil,
		},
		{
			name:   "register existing chat",
			chatID: 1234,
			rep: func() *MemoryChatRepository {
				repo := NewMemoryChatRepository()
				repo.chats[1234] = struct{}{}
				return repo
			}(),
			wantErrIs: pkgerror.ErrRegisterChatAlreadyExists,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			err := tc.rep.Register(ctx, tc.chatID)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			assert.True(t, tc.rep.IsExists(ctx, tc.chatID), "chat %d was not registered", tc.chatID)
		})
	}
}

func TestChatRepositoryUnregister(t *testing.T) {
	t.Parallel()

	type TestCase struct {
		name      string
		chatID    domain.ChatID
		rep       *MemoryChatRepository
		wantErrIs error
	}

	testcases := []TestCase{
		{
			name:   "unregister existing chat",
			chatID: 1234,
			rep: func() *MemoryChatRepository {
				repo := NewMemoryChatRepository()
				repo.chats[1234] = struct{}{}
				return repo
			}(),
			wantErrIs: nil,
		},
		{
			name:      "unregister non-existing chat",
			chatID:    1234,
			rep:       NewMemoryChatRepository(),
			wantErrIs: pkgerror.ErrUnregisterChatDoesntExist,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			err := tc.rep.Unregister(ctx, tc.chatID)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			assert.False(t, tc.rep.IsExists(ctx, tc.chatID), "chat %d was not unregistered", tc.chatID)
		})
	}
}

func TestChatRepositoryIsExists(t *testing.T) {
	t.Parallel()

	type TestCase struct {
		name   string
		chatID domain.ChatID
		rep    *MemoryChatRepository
		want   bool
	}

	testcases := []TestCase{
		{
			name:   "check existing chat",
			chatID: 1234,
			rep: func() *MemoryChatRepository {
				repo := NewMemoryChatRepository()
				repo.chats[1234] = struct{}{}
				return repo
			}(),
			want: true,
		},
		{
			name:   "check non-existing chat",
			chatID: 1234,
			rep:    NewMemoryChatRepository(),
			want:   false,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			got := tc.rep.IsExists(ctx, tc.chatID)
			assert.Equal(t, tc.want, got)
		})
	}
}
