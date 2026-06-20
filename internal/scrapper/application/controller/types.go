package delivery

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/botapi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/scrapperapi"
)

type LinkResponse = scrapperapi.LinkResponse
type AddLinkRequest = scrapperapi.AddLinkRequest
type RemoveLinkRequest = scrapperapi.RemoveLinkRequest
type ListLinksResponse = scrapperapi.ListLinksResponse
type SubscriptionTagResponse = scrapperapi.SubscriptionTagResponse
type ListSubscriptionTagsResponse = scrapperapi.ListSubscriptionTagsResponse
type CreateSubscriptionTagRequest = scrapperapi.CreateSubscriptionTagRequest
type UpdateSubscriptionTagRequest = scrapperapi.UpdateSubscriptionTagRequest
type DeleteSubscriptionTagRequest = scrapperapi.DeleteSubscriptionTagRequest
type ErrorResponse = botapi.APIErrorResponse
