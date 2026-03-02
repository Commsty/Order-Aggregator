package interfaces

import (
	"context"
	"order-service/internal/application/domain"
	"order-service/internal/application/dto/requests"

	"github.com/google/uuid"
)

type IdempotencyService interface {
	CheckIdempotency(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error)
	SetIdempotency(userID uuid.UUID, idempotencyKey string, orderID uuid.UUID)
}

type OrderService interface {
	CreateOrder(context.Context, *domain.Order) (uuid.UUID, error)
}

type MenuService interface {
	OrderData(req *requests.OrderCreationRequest) (*domain.Order, error)
}
