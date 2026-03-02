package grpcsrv

import (
	"context"
	"log/slog"
	"order-service/internal/app/logging"
	"order-service/internal/application/usecases"
	infraerr "order-service/internal/delivery/errors"
	"order-service/internal/delivery/parsers"
	pb "order-service/pb/order"

	"google.golang.org/grpc"
)

type serverAPI struct {
	pb.UnimplementedOrderServiceServer
	command *usecases.CreateOrder
	log     *slog.Logger
}

func Register(
	gRPC *grpc.Server,
	command *usecases.CreateOrder,
	log *slog.Logger,
) {
	pb.RegisterOrderServiceServer(gRPC, &serverAPI{
		command: command,
		log:     log,
	})
}

func (s *serverAPI) CreateOrder(
	ctx context.Context,
	req *pb.CreateOrderRequest,
) (*pb.CreateOrderResponse, error) {
	const op = "grpcsrv.CreateOrder"

	reqDto, err := parsers.ToDTO(req)
	if err != nil {
		s.log.Error("Order creation failed", logging.JSONPretty("error", infraerr.ToLogError(err)))
		return nil, infraerr.ToGRPCError(err)
	}

	resp, err := s.command.CreateOrder(ctx, reqDto)
	if err != nil {
		s.log.Error("Order creation failed", logging.JSONPretty("error", infraerr.ToLogError(err)))
		return nil, infraerr.ToGRPCError(err)
	}

	return &pb.CreateOrderResponse{
		OrderId: resp.OrderID.String(),
	}, nil
}
