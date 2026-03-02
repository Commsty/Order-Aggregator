package ordersrv

import (
	orderdto "api-gateway/internal/application/dto/order"
	apperr "api-gateway/internal/application/errors"
	om "api-gateway/internal/infrastructure/mappers/order-service"
	op "api-gateway/internal/infrastructure/parsers/errors/order-service"
	pb "api-gateway/pb/order"
	"context"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderClient struct {
	client pb.OrderServiceClient
	mapper *om.Mapper
	parser *op.ErrorParser
	log    *slog.Logger
}

func NewOrderClient(
	address string,
	mapper *om.Mapper,
	parser *op.ErrorParser,
	log *slog.Logger,
) *OrderClient {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	return &OrderClient{
		client: pb.NewOrderServiceClient(conn),
		mapper: mapper,
		parser: parser,
		log:    log,
	}
}

func (o *OrderClient) CreateOrder(ctx context.Context, req *orderdto.OrderCreationRequest) (*orderdto.OrderCreationResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, &apperr.AppError{
			Group:    apperr.RequestTimeout,
			Err:      apperr.ErrClientTimeout,
			Metadata: map[string]string{"reason": "order-service timeout"},
		}
	}

	grpcReq := o.mapper.ToCreationRequest(req)

	grpcResp, err := o.client.CreateOrder(ctx, grpcReq)
	if err != nil {
		return nil, o.parser.ToDomainError(err)
	}

	resp := o.mapper.ToCreationResponse(grpcResp)

	return resp, nil
}
