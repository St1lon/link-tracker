package repositorysql

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type ChatRepository struct {
	pool *pgxpool.Pool
}

func NewSQLChatRepository(pool *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{pool: pool}
}

func (r *ChatRepository) Register(ctx context.Context, chatID domain.ChatID) error {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO chats (chat_id) VALUES ($1) ON CONFLICT (chat_id) DO NOTHING`,
		int64(chatID),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pkgerrors.ErrRegisterChatAlreadyExists
	}
	return nil
}

func (r *ChatRepository) Unregister(ctx context.Context, chatID domain.ChatID) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM chats WHERE chat_id = $1`,
		int64(chatID),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pkgerrors.ErrUnregisterChatDoesntExist
	}
	return nil
}

func (r *ChatRepository) IsExists(ctx context.Context, chatID domain.ChatID) bool {
	var count int
	_ = r.pool.QueryRow(ctx,
		`SELECT COUNT(1) FROM chats WHERE chat_id = $1`,
		int64(chatID),
	).Scan(&count)
	return count > 0
}

var _ domain.ChatRepository = (*ChatRepository)(nil)
