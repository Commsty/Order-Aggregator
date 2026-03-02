package usecases

import (
	"context"
	"log/slog"
	"order-service/internal/application/dto/requests"
	"order-service/internal/application/dto/responses"
	"order-service/internal/application/interfaces"
	"order-service/internal/application/presenters"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type CreateOrder struct {
	log                *slog.Logger
	validator          *validator.Validate
	presenter          *presenters.ValidationPresenter
	menuService        interfaces.MenuService
	orderService       interfaces.OrderService
	idempotencyService interfaces.IdempotencyService
}

func NewCreateOrderCmd(
	log *slog.Logger,
	validator *validator.Validate,
	presenter *presenters.ValidationPresenter,
	menuService interfaces.MenuService,
	orderService interfaces.OrderService,
	idmpSrv interfaces.IdempotencyService,
) *CreateOrder {
	return &CreateOrder{
		log:                log,
		validator:          validator,
		presenter:          presenter,
		menuService:        menuService,
		orderService:       orderService,
		idempotencyService: idmpSrv,
	}
}

func (c CreateOrder) CreateOrder(
	ctx context.Context,
	req *requests.OrderCreationRequest,
) (*responses.OrderCreationResponse, error) {

	// incoming data validation
	if err := c.validator.Struct(req); err != nil {
		return nil, c.presenter.PresentError(err)
	}

	// check order existance with idempotency key
	existing, err := c.idempotencyService.CheckIdempotency(ctx, req.UserID, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	// return if exists
	if existing != uuid.Nil {
		return makeResponse(existing), nil
	}

	// fetch data about order from menu-service
	order, err := c.menuService.OrderData(req)
	if err != nil {
		return nil, err
	}

	// save order to database
	orderID, err := c.orderService.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	// async save idempotency key to cache
	c.idempotencyService.SetIdempotency(req.UserID, req.IdempotencyKey, orderID)

	return makeResponse(orderID), nil
}

func makeResponse(orderID uuid.UUID) *responses.OrderCreationResponse {
	return &responses.OrderCreationResponse{
		OrderID: orderID,
	}
}
