package redis

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	apperr "order-service/internal/application/errors"
	infraerr "order-service/internal/infrastructure/errors"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type KVRepository struct {
	log    *slog.Logger
	client *redis.Client
}

func NewKVRepository(client *redis.Client, log *slog.Logger) *KVRepository {
	return &KVRepository{
		log:    log,
		client: client,
	}
}

func (r *KVRepository) GetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	const op = "redis.GetIdempotencyOrder"

	key := buildIdempotencyKey(userID, idempotencyKey)

	result, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrIdempotencyKeyNotFound,
			Group:         apperr.NotFound,
			ClientError:   apperr.ErrIdempotencyKeyNotFound,
			Metadata:      map[string]string{"idempotencyKey": key},
		}
	} else if err != nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: err,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	orderID, err := uuid.Parse(result)
	if err != nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: err,
			Group:         apperr.Validation,
			ClientError:   apperr.ErrInternal,
			Metadata:      map[string]string{"order_id": orderID.String()},
		}
	}

	return orderID, nil
}

func (r *KVRepository) SetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string, orderID uuid.UUID) (uuid.UUID, error) {
	const (
		op  = "redis.SetIdempotencyOrder"
		ttl = 60 // in seconds
	)

	scriptString := fmt.Sprintf(`
		local existing = redis.call('GET', KEYS[1])
		if existing then
			return {0, existing}
		end
		redis.call('SET', KEYS[1], ARGV[1], 'EX', %s)
		return {1, ARGV[1]}
	`, strconv.Itoa(ttl))

	key := buildIdempotencyKey(userID, idempotencyKey)

	script := redis.NewScript(scriptString)

	result, err := script.Run(ctx, r.client, []string{key}, orderID.String()).Result()
	if err != nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: err,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	if slice, ok := result.([]any); ok && len(slice) == 2 {
		status := slice[0].(int64)
		orderIDStr := slice[1].(string)

		orderID, err := uuid.Parse(orderIDStr)
		if err != nil {
			return uuid.Nil, &apperr.AppError{
				Op:            op,
				InternalError: apperr.ErrIncorrectOrderIDFormat,
				Group:         apperr.Internal,
				ClientError:   apperr.ErrInternal,
			}
		}

		if status == 0 {
			r.log.Warn(apperr.WarnIdempotencyKeyExisted)
		}

		return orderID, nil
	}

	return uuid.Nil, &apperr.AppError{
		Op:            op,
		InternalError: infraerr.ErrKVInsertionFailed,
		Group:         apperr.Internal,
		ClientError:   apperr.ErrInternal,
	}
}

func buildIdempotencyKey(userID uuid.UUID, idempotencyKey string) string {
	return fmt.Sprintf("idempotent:user:%s:key:%s", userID, idempotencyKey)
}
