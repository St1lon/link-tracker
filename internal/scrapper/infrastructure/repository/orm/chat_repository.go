package repositoryorm

import (
	"context"

	"gorm.io/gorm"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

type ChatRepository struct {
	ormConn
}

func NewOrmChatRepository(db *gorm.DB) *ChatRepository {
	return &ChatRepository{ormConn: ormConn{db: db}}
}

func (r *ChatRepository) Register(ctx context.Context, chatID domain.ChatID) error {
	db := r.session(ctx)
	result := db.Where(Chat{ChatID: int64(chatID)}).FirstOrCreate(&Chat{ChatID: int64(chatID)})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return pkgerrors.ErrRegisterChatAlreadyExists
	}
	return nil
}

func (r *ChatRepository) Unregister(ctx context.Context, chatID domain.ChatID) error {
	db := r.session(ctx)
	result := db.Where("chat_id = ?", int64(chatID)).Delete(&Chat{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return pkgerrors.ErrUnregisterChatDoesntExist
	}
	return nil
}

func (r *ChatRepository) IsExists(ctx context.Context, chatID domain.ChatID) bool {
	var count int64
	r.session(ctx).Model(&Chat{}).Where("chat_id = ?", int64(chatID)).Count(&count)
	return count > 0
}

var _ domain.ChatRepository = (*ChatRepository)(nil)
