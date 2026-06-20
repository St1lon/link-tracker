package mocks

import (
	"context"

	mock "github.com/stretchr/testify/mock"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type ChatRepository struct {
	mock.Mock
}

func (_m *ChatRepository) EXPECT() *mock.Mock {
	return &_m.Mock
}

func (_m *ChatRepository) Register(ctx context.Context, chatID domain.ChatID) error {
	ret := _m.Called(ctx, chatID)
	if len(ret) == 0 {
		panic("no return value specified for Register")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID) error); ok {
		return fn(ctx, chatID)
	}
	return ret.Error(0)
}

func (_m *ChatRepository) Unregister(ctx context.Context, chatID domain.ChatID) error {
	ret := _m.Called(ctx, chatID)
	if len(ret) == 0 {
		panic("no return value specified for Unregister")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID) error); ok {
		return fn(ctx, chatID)
	}
	return ret.Error(0)
}

func (_m *ChatRepository) IsExists(ctx context.Context, chatID domain.ChatID) bool {
	ret := _m.Called(ctx, chatID)
	if len(ret) == 0 {
		panic("no return value specified for IsExists")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID) bool); ok {
		return fn(ctx, chatID)
	}
	return ret.Get(0).(bool)
}

func NewChatRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *ChatRepository {
	m := &ChatRepository{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
