package interfaces

import (
	"context"

	"github.com/google/uuid"
)

type KVRepository interface {
	GetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error)
	SetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string, orderID uuid.UUID) (uuid.UUID, error)
}
