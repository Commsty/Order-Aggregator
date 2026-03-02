package parsers

import (
	orderdto "api-gateway/internal/application/dto/order"
	apperr "api-gateway/internal/application/errors"
	infraerr "api-gateway/internal/delivery/errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type OrderParser struct {
	log *slog.Logger
}

func NewOrderParser(
	log *slog.Logger,
) *OrderParser {
	return &OrderParser{
		log: log,
	}
}

func (p OrderParser) ParseOrderCreationRequest(c echo.Context) (*orderdto.OrderCreationRequest, error) {
	const op = "parsers.ParseOrderCreationRequest"

	var cafeID, userID uuid.UUID
	var err error
	if cafeID, err = uuid.Parse(c.Param("cafe_id")); err != nil {
		return nil, &apperr.AppError{
			Group:    apperr.Validation,
			Err:      apperr.ErrIncorrectCafeIDFormat,
			Metadata: map[string]string{"cafe_id": c.Param("cafe_id")},
		}
	}

	if userID, err = uuid.Parse(c.Get("user_id").(string)); err != nil {
		return nil, &apperr.AppError{
			Group:    apperr.Validation,
			Err:      apperr.ErrIncorrectUserIDFormat,
			Metadata: map[string]string{"user_id": c.Get("user_id").(string)},
		}
	}

	var idempKey string
	var ok bool
	if idempKey, ok = c.Get("idempotency_key").(string); !ok {
		return nil, &apperr.AppError{
			Group: apperr.Validation,
			Err:   infraerr.ErrIdempotencyKeyNotSet,
		}
	}

	req := orderdto.OrderCreationRequest{
		IdempotencyKey: idempKey,
		CafeID:         cafeID.String(),
		UserID:         userID.String(),
	}

	if err := c.Bind(&req); err != nil {
		return nil, &apperr.AppError{
			Group: apperr.Validation,
			Err:   infraerr.ErrIncorrectRequestStructure,
		}
	}

	return &req, nil
}
