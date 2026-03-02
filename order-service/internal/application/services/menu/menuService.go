package menusrv

import (
	"log/slog"
	"order-service/internal/application/domain"
	"order-service/internal/application/dto/requests"
	"order-service/internal/application/interfaces"

	"github.com/shopspring/decimal"
)

type menuService struct {
	client interfaces.MenuClient
	log    *slog.Logger
}

func NewMenuService(
	log *slog.Logger,
	client interfaces.MenuClient,
) *menuService {
	return &menuService{
		log:    log,
		client: client,
	}
}

func (s menuService) OrderData(req *requests.OrderCreationRequest) (*domain.Order, error) {
	var positions []domain.Position
	var totalPrice = decimal.NewFromInt(0)
	for _, pos := range req.Positions {

		item, err := s.client.ItemByID(pos.MenuItemID)
		if err != nil {
			return nil, err
		}

		size, err := s.client.SizeByID(pos.SizeID)
		if err != nil {
			return nil, err
		}

		var toppings []domain.Topping
		for _, top := range pos.Toppings {
			topping, err := s.client.ToppingByID(top.ToppingID)
			if err != nil {
				return nil, err
			}

			toppings = append(toppings, *topping)
		}

		position := domain.Position{
			Item:     item,
			Size:     size,
			Quantity: pos.Quantity,
			Toppings: toppings,
		}

		positions = append(positions, position)
		totalPrice = totalPrice.Add(position.GetPrice())
	}

	return &domain.Order{
		UserID:         req.UserID,
		IdempotencyKey: req.IdempotencyKey,
		CafeID:         req.CafeID,
		Positions:      positions,
		TotalPrice:     totalPrice,
	}, nil
}
