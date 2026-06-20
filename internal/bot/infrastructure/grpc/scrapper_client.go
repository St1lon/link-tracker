package botgrpc

import (
	appclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/port"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/grpc/scrapperv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ScrapperGrpcClient struct {
	client scrapperv1.ScrapperServiceClient
}

func NewScrapperGrpcClient(addr string) (*ScrapperGrpcClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return &ScrapperGrpcClient{client: scrapperv1.NewScrapperServiceClient(conn)}, nil
}

var _ appclient.ScrapperService = (*ScrapperGrpcClient)(nil)
