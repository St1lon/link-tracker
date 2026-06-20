package register

import (
	"context"
	"log/slog"
)

type Usecase struct {
	chatRepo ChatRepository
	logger   *slog.Logger
}

func NewUsecase(chatRepo ChatRepository, logger *slog.Logger) *Usecase {
	return &Usecase{chatRepo: chatRepo, logger: logger}
}

func (u *Usecase) Execute(ctx context.Context, req *Request) error {
	if err := req.Validate(); err != nil {
		return err
	}
	if err := u.chatRepo.Register(ctx, req.ChatID); err != nil {
		u.logger.Warn("register chat failed", slog.Any("chat_id", req.ChatID), slog.String("err", err.Error()))
		return err
	}
	u.logger.Info("chat registered", slog.Any("chat_id", req.ChatID))
	return nil
}
