package ordersrv

import (
	"context"
	"errors"
	"log/slog"
	"order-service/internal/application/domain"
	apperr "order-service/internal/application/errors"
	"order-service/internal/application/interfaces"

	"github.com/google/uuid"
)

type orderService struct {
	log *slog.Logger
	db  interfaces.OrderRepository
}

func NewOrderService(
	log *slog.Logger,
	db interfaces.OrderRepository,
) *orderService {
	return &orderService{
		log: log,
		db:  db,
	}
}

func (o orderService) CreateOrder(ctx context.Context, order *domain.Order) (uuid.UUID, error) {

	orderID, err := o.db.CreateOrder(ctx, order)
	if errors.Is(err, apperr.ErrUniqueValue) {
		// fallback - return id of existing order
		return o.db.GetByIdempotencyKey(ctx, order.UserID, order.IdempotencyKey)
	} else if err != nil {
		// internal error case
		return uuid.Nil, err
	}

	return orderID, nil
}
