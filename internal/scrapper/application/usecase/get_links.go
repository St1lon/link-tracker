package usecase

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	pkgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func (uc *ScrapperUseCase) GetLinks(chatID domain.ChatId) ([]*domain.TrackedLink, error) {
	if !uc.repChats.IsExists(chatID) {
		return nil, pkgerror.New("GetLinks", "chat not found")
	}
	return uc.repLinks.GetByChatID(chatID), nil
}

func (uc *ScrapperUseCase) GetLinksByLabel(chatID domain.ChatId, label string) ([]*domain.TrackedLink, error) {
	if !uc.repChats.IsExists(chatID) {
		return nil, pkgerror.New("GetLinksByLabel", "chat not found")
	}
	return uc.repLinks.GetByOptions(chatID, label), nil
}
