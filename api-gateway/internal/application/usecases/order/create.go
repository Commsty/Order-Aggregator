package ordercmd

import (
	orderdto "api-gateway/internal/application/dto/order"
	"api-gateway/internal/application/presenters"
	ordersrv "api-gateway/internal/infrastructure/clients/order-service"
	"context"

	"github.com/go-playground/validator/v10"
)

type CreateOrderCmd struct {
	validator *validator.Validate
	presenter *presenters.ValidationPresenter
	client    *ordersrv.OrderClient
}

func NewCreateOrderCmd(
	validator *validator.Validate,
	presenter *presenters.ValidationPresenter,
	client *ordersrv.OrderClient,
) *CreateOrderCmd {
	return &CreateOrderCmd{
		validator: validator,
		presenter: presenter,
		client:    client,
	}
}

func (c CreateOrderCmd) CreateOrder(ctx context.Context, req *orderdto.OrderCreationRequest) (
	*orderdto.OrderCreationResponse, error) {

	if err := c.validator.Struct(req); err != nil {
		return nil, c.presenter.PresentError(err)
	}

	var resp *orderdto.OrderCreationResponse
	var err error
	if resp, err = c.client.CreateOrder(ctx, req); err != nil {
		return nil, err
	}

	return resp, nil
}
