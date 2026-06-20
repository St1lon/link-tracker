package mocks

import (
	"context"

	mock "github.com/stretchr/testify/mock"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type SubscriptionRepository struct {
	mock.Mock
}

func (_m *SubscriptionRepository) EXPECT() *mock.Mock {
	return &_m.Mock
}

func (_m *SubscriptionRepository) Insert(ctx context.Context, chatID domain.ChatID, linkID int64) (int64, error) {
	ret := _m.Called(ctx, chatID, linkID)
	if len(ret) == 0 {
		panic("no return value specified for Insert")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID, int64) (int64, error)); ok {
		return fn(ctx, chatID, linkID)
	}
	var r0 int64
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(int64)
	}
	return r0, ret.Error(1)
}

func (_m *SubscriptionRepository) DeleteByChatAndLink(ctx context.Context, chatID domain.ChatID, linkID int64) (bool, error) {
	ret := _m.Called(ctx, chatID, linkID)
	if len(ret) == 0 {
		panic("no return value specified for DeleteByChatAndLink")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID, int64) (bool, error)); ok {
		return fn(ctx, chatID, linkID)
	}
	var r0 bool
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(bool)
	}
	return r0, ret.Error(1)
}

func (_m *SubscriptionRepository) CountByLinkID(ctx context.Context, linkID int64) (int64, error) {
	ret := _m.Called(ctx, linkID)
	if len(ret) == 0 {
		panic("no return value specified for CountByLinkID")
	}
	if fn, ok := ret.Get(0).(func(context.Context, int64) (int64, error)); ok {
		return fn(ctx, linkID)
	}
	var r0 int64
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(int64)
	}
	return r0, ret.Error(1)
}

func NewSubscriptionRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *SubscriptionRepository {
	m := &SubscriptionRepository{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
