package mocks

import (
	"context"

	mock "github.com/stretchr/testify/mock"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository struct {
	mock.Mock
}

func (_m *LinkRepository) EXPECT() *mock.Mock {
	return &_m.Mock
}

func (_m *LinkRepository) UpsertURL(ctx context.Context, url domain.URL) (int64, error) {
	ret := _m.Called(ctx, url)
	if len(ret) == 0 {
		panic("no return value specified for UpsertURL")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.URL) (int64, error)); ok {
		return fn(ctx, url)
	}
	var r0 int64
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(int64)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetIDByURL(ctx context.Context, url domain.URL) (int64, error) {
	ret := _m.Called(ctx, url)
	if len(ret) == 0 {
		panic("no return value specified for GetIDByURL")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.URL) (int64, error)); ok {
		return fn(ctx, url)
	}
	var r0 int64
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(int64)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) DeleteByID(ctx context.Context, linkID int64) error {
	ret := _m.Called(ctx, linkID)
	if len(ret) == 0 {
		panic("no return value specified for DeleteByID")
	}
	if fn, ok := ret.Get(0).(func(context.Context, int64) error); ok {
		return fn(ctx, linkID)
	}
	return ret.Error(0)
}

func (_m *LinkRepository) GetByChatID(ctx context.Context, chatID domain.ChatID) ([]*domain.TrackedLink, error) {
	ret := _m.Called(ctx, chatID)
	if len(ret) == 0 {
		panic("no return value specified for GetByChatID")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID) ([]*domain.TrackedLink, error)); ok {
		return fn(ctx, chatID)
	}
	var r0 []*domain.TrackedLink
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]*domain.TrackedLink)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetByOptions(ctx context.Context, chatID domain.ChatID, tag string) ([]*domain.TrackedLink, error) {
	ret := _m.Called(ctx, chatID, tag)
	if len(ret) == 0 {
		panic("no return value specified for GetByOptions")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.ChatID, string) ([]*domain.TrackedLink, error)); ok {
		return fn(ctx, chatID, tag)
	}
	var r0 []*domain.TrackedLink
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]*domain.TrackedLink)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetAll(ctx context.Context) ([]*domain.Link, error) {
	ret := _m.Called(ctx)
	if len(ret) == 0 {
		panic("no return value specified for GetAll")
	}
	if fn, ok := ret.Get(0).(func(context.Context) ([]*domain.Link, error)); ok {
		return fn(ctx)
	}
	var r0 []*domain.Link
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]*domain.Link)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetAllPaginated(ctx context.Context, limit int, offset int) ([]*domain.Link, error) {
	ret := _m.Called(ctx, limit, offset)
	if len(ret) == 0 {
		panic("no return value specified for GetAllPaginated")
	}
	if fn, ok := ret.Get(0).(func(context.Context, int, int) ([]*domain.Link, error)); ok {
		return fn(ctx, limit, offset)
	}
	var r0 []*domain.Link
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]*domain.Link)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) SaveLinkState(ctx context.Context, link *domain.Link) error {
	ret := _m.Called(ctx, link)
	if len(ret) == 0 {
		panic("no return value specified for SaveLinkState")
	}
	if fn, ok := ret.Get(0).(func(context.Context, *domain.Link) error); ok {
		return fn(ctx, link)
	}
	return ret.Error(0)
}

func (_m *LinkRepository) GetSubscribers(ctx context.Context, url domain.URL) ([]domain.ChatID, error) {
	ret := _m.Called(ctx, url)
	if len(ret) == 0 {
		panic("no return value specified for GetSubscribers")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.URL) ([]domain.ChatID, error)); ok {
		return fn(ctx, url)
	}
	var r0 []domain.ChatID
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]domain.ChatID)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetSubscribersWithOptions(ctx context.Context, url domain.URL) ([]domain.SubscriberWithOptions, error) {
	ret := _m.Called(ctx, url)
	if len(ret) == 0 {
		panic("no return value specified for GetSubscribersWithOptions")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.URL) ([]domain.SubscriberWithOptions, error)); ok {
		return fn(ctx, url)
	}
	var r0 []domain.SubscriberWithOptions
	if ret.Get(0) != nil {
		r0 = ret.Get(0).([]domain.SubscriberWithOptions)
	}
	return r0, ret.Error(1)
}

func (_m *LinkRepository) GetCheckOptions(ctx context.Context, url domain.URL) (domain.CheckOptions, error) {
	ret := _m.Called(ctx, url)
	if len(ret) == 0 {
		panic("no return value specified for GetCheckOptions")
	}
	if fn, ok := ret.Get(0).(func(context.Context, domain.URL) (domain.CheckOptions, error)); ok {
		return fn(ctx, url)
	}
	var r0 domain.CheckOptions
	if ret.Get(0) != nil {
		r0 = ret.Get(0).(domain.CheckOptions)
	}
	return r0, ret.Error(1)
}

func NewLinkRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *LinkRepository {
	m := &LinkRepository{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
