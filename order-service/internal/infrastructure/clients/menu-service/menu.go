package menucl

import (
	"log/slog"
	"order-service/internal/application/domain"
	pb "order-service/pb/menu"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type menuClient struct {
	client pb.MenuServiceClient
	log    *slog.Logger
}

func NewMenuClient(
	address string,
	log *slog.Logger,
) *menuClient {

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	return &menuClient{
		client: pb.NewMenuServiceClient(conn),
		log:    log,
	}
}

func (c *menuClient) ItemByID(id uuid.UUID) (*domain.Item, error) {
	return &domain.Item{
		Name:  "Test Item",
		Price: decimal.NewFromInt(100),
	}, nil
}

func (c *menuClient) SizeByID(id uuid.UUID) (*domain.Size, error) {
	return &domain.Size{
		Name:            "Standard",
		PriceDifference: decimal.NewFromInt(0),
	}, nil
}

func (c *menuClient) ToppingByID(id uuid.UUID) (*domain.Topping, error) {
	return &domain.Topping{
		Name:  "Standard topping",
		Price: decimal.NewFromInt(50),
	}, nil
}
