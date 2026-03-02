package idempsrv

import (
	"context"
	"errors"
	"log/slog"
	apperr "order-service/internal/application/errors"
	"order-service/internal/application/interfaces"
	"time"

	"github.com/google/uuid"
)

type idempotencyService struct {
	log *slog.Logger
	kv  interfaces.KVRepository
	db  interfaces.OrderRepository
}

func NewIdempotencyService(
	log *slog.Logger,
	kv interfaces.KVRepository,
	db interfaces.OrderRepository,
) *idempotencyService {
	return &idempotencyService{
		log: log,
		kv:  kv,
		db:  db,
	}
}

func (i idempotencyService) CheckIdempotency(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {

	// cache checkup
	existing, err := i.kv.GetIdempotencyOrder(ctx, userID, idempotencyKey)
	if errors.Is(err, apperr.ErrIdempotencyKeyNotFound) {
		return uuid.Nil, nil
	} else if err == nil {
		return existing, nil
	}

	// main db fallback
	// if cache check failed
	existing, err = i.db.GetByIdempotencyKey(ctx, userID, idempotencyKey)
	if errors.Is(err, apperr.ErrIdempotencyKeyNotFound) {
		return uuid.Nil, nil
	} else if err != nil {
		return uuid.Nil, err
	}

	return existing, nil
}

func (i idempotencyService) SetIdempotency(userID uuid.UUID, idempotencyKey string, orderID uuid.UUID) {

	const saveTime = 5 * time.Second

	go func() {
		saveCtx, cancel := context.WithTimeout(context.Background(), saveTime)
		defer cancel()

		_, err := i.kv.SetIdempotencyOrder(saveCtx, userID, idempotencyKey, orderID)
		if err != nil {
			i.log.Warn(apperr.WarnIdempotencyKeyInsertionFailed)
		}
	}()
}
