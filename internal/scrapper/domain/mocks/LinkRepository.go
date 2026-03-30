package mocks

import (
	mock "github.com/stretchr/testify/mock"
	domain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type LinkRepository struct {
	mock.Mock
}

func (_m *LinkRepository) EXPECT() *mock.Mock {
	return &_m.Mock
}

func (_m *LinkRepository) Add(chatID domain.ChatId, link *domain.Link, sub *domain.Subscription) error {
	ret := _m.Called(chatID, link, sub)
	if len(ret) == 0 {
		panic("no return value specified for Add")
	}
	if fn, ok := ret.Get(0).(func(domain.ChatId, *domain.Link, *domain.Subscription) error); ok {
		return fn(chatID, link, sub)
	}
	return ret.Error(0)
}

func (_m *LinkRepository) Remove(chatID domain.ChatId, link *domain.Link) error {
	ret := _m.Called(chatID, link)
	if len(ret) == 0 {
		panic("no return value specified for Remove")
	}
	if fn, ok := ret.Get(0).(func(domain.ChatId, *domain.Link) error); ok {
		return fn(chatID, link)
	}
	return ret.Error(0)
}

func (_m *LinkRepository) GetByChatID(chatID domain.ChatId) []*domain.TrackedLink {
	ret := _m.Called(chatID)
	if len(ret) == 0 {
		panic("no return value specified for GetByChatID")
	}
	if fn, ok := ret.Get(0).(func(domain.ChatId) []*domain.TrackedLink); ok {
		return fn(chatID)
	}
	if ret.Get(0) == nil {
		return nil
	}
	return ret.Get(0).([]*domain.TrackedLink)
}

func (_m *LinkRepository) GetByOptions(chatID domain.ChatId, tag string) []*domain.TrackedLink {
	ret := _m.Called(chatID, tag)
	if len(ret) == 0 {
		panic("no return value specified for GetByOptions")
	}
	if fn, ok := ret.Get(0).(func(domain.ChatId, string) []*domain.TrackedLink); ok {
		return fn(chatID, tag)
	}
	if ret.Get(0) == nil {
		return nil
	}
	return ret.Get(0).([]*domain.TrackedLink)
}

func (_m *LinkRepository) GetAll() []*domain.Link {
	ret := _m.Called()
	if len(ret) == 0 {
		panic("no return value specified for GetAll")
	}
	if fn, ok := ret.Get(0).(func() []*domain.Link); ok {
		return fn()
	}
	if ret.Get(0) == nil {
		return nil
	}
	return ret.Get(0).([]*domain.Link)
}

func (_m *LinkRepository) GetSubscribers(url domain.URL) []domain.ChatId {
	ret := _m.Called(url)
	if len(ret) == 0 {
		panic("no return value specified for GetSubscribers")
	}
	if fn, ok := ret.Get(0).(func(domain.URL) []domain.ChatId); ok {
		return fn(url)
	}
	if ret.Get(0) == nil {
		return nil
	}
	return ret.Get(0).([]domain.ChatId)
}

func (_m *LinkRepository) GetCheckOptions(url domain.URL) domain.CheckOptions {
	ret := _m.Called(url)
	if len(ret) == 0 {
		panic("no return value specified for GetCheckOptions")
	}
	if fn, ok := ret.Get(0).(func(domain.URL) domain.CheckOptions); ok {
		return fn(url)
	}
	if ret.Get(0) == nil {
		return domain.CheckOptions{}
	}
	return ret.Get(0).(domain.CheckOptions)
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
