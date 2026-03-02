package interfaces

import (
	"context"
	"order-service/internal/application/domain"

	"github.com/google/uuid"
)

type OrderRepository interface {
	CreateOrder(context.Context, *domain.Order) (uuid.UUID, error)
	GetByIdempotencyKey(context.Context, uuid.UUID, string) (uuid.UUID, error)
}
