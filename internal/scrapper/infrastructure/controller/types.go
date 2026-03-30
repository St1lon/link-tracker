package api

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

type LinkResponse = scrapperapi.LinkResponse
type AddLinkRequest = scrapperapi.AddLinkRequest
type RemoveLinkRequest = scrapperapi.RemoveLinkRequest
type ListLinksResponse = scrapperapi.ListLinksResponse
type ApiErrorResponse = botapi.ApiErrorResponse
