package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"order-service/internal/application/domain"
	apperr "order-service/internal/application/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOrderRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresOrderRepository(pool *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{
		pool: pool,
	}
}

func (r *PostgresOrderRepository) CreateOrder(ctx context.Context, order *domain.Order) (uuid.UUID, error) {
	const op = "database.CreateOrder"

	if order == nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrNilPointer,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	body, err := json.Marshal(order)
	if err != nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrStructMarshal,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	const query = `
		INSERT INTO orders (user_id, idempotency_key, cafe_id, body, total_price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id uuid.UUID

	if err := r.pool.QueryRow(ctx, query, order.UserID, order.IdempotencyKey, order.CafeID, body, order.TotalPrice).Scan(&id); err != nil {

		if isUniqueError(err) {
			return uuid.Nil, &apperr.AppError{
				Op:            op,
				InternalError: apperr.ErrUniqueValue,
				Group:         apperr.Internal,
				ClientError:   apperr.ErrInternal,
				Metadata: map[string]string{
					"user_id":         order.UserID.String(),
					"idempotency_key": order.IdempotencyKey,
				},
			}
		}

		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: err,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	return id, nil
}

func isUniqueError(err error) bool {
	if err == nil {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}

	return false
}

func (r *PostgresOrderRepository) GetByIdempotencyKey(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	const op = "database.GetByIdempotencyKey"

	const query = `
		SELECT id
		FROM orders
		WHERE user_id = $1 AND idempotency_key = $2
		LIMIT 1
	`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, query, userID, idempotencyKey).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, &apperr.AppError{
				Op:            op,
				InternalError: apperr.ErrIdempotencyKeyNotFound,
				Group:         apperr.NotFound,
				ClientError:   apperr.ErrIdempotencyKeyNotFound,
				Metadata: map[string]string{
					"user_id":         userID.String(),
					"idempotency_key": idempotencyKey,
				},
			}
		}

		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: err,
			Group:         apperr.Internal,
			ClientError:   apperr.ErrInternal,
		}
	}

	return id, nil
}
