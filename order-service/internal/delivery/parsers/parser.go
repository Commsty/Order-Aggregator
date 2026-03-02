package parsers

import (
	"order-service/internal/application/dto/requests"
	apperr "order-service/internal/application/errors"
	pb "order-service/pb/order"

	"github.com/google/uuid"
)

func ToDTO(req *pb.CreateOrderRequest) (*requests.OrderCreationRequest, error) {

	userID, err := parseUUID(req.UserId, "ыuser_id", apperr.ErrIncorrectUserIDFormat)
	if err != nil {
		return nil, err
	}
	cafeID, err := parseUUID(req.CafeId, "cafe_id", apperr.ErrIncorrectCafeIDFormat)
	if err != nil {
		return nil, err
	}

	requestDto := requests.OrderCreationRequest{
		IdempotencyKey: req.IdempotencyKey,
		UserID:         userID,
		CafeID:         cafeID,
		Positions:      make([]requests.Position, 0, len(req.Positions)),
	}

	for _, elem := range req.Positions {
		itemID, err := parseUUID(elem.ItemId, "item_id", apperr.ErrIncorrectItemIDFormat)
		if err != nil {
			return nil, err
		}
		sizeID, err := parseUUID(elem.SizeId, "size_id", apperr.ErrIncorrectSizeIDFormat)
		if err != nil {
			return nil, err
		}

		pos := requests.Position{
			MenuItemID: itemID,
			SizeID:     sizeID,
			Quantity:   elem.Quantity,
			Toppings:   make([]requests.Topping, 0, len(elem.Toppings)),
		}

		for _, top := range elem.Toppings {
			toppingID, err := parseUUID(top.ToppingId, "topping_id", apperr.ErrIncorrectToppingIDFormat)
			if err != nil {
				return nil, err
			}
			pos.Toppings = append(pos.Toppings, requests.Topping{
				ToppingID: toppingID,
				Portion:   top.Portion,
			})
		}

		requestDto.Positions = append(requestDto.Positions, pos)
	}

	return &requestDto, nil
}

func parseUUID(value string, metaKey string, formatErr error) (uuid.UUID, error) {
	const op = "parsers.parseUUID"

	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, &apperr.AppError{
			Op:            op,
			InternalError: apperr.ErrLogic,
			Group:         apperr.Validation,
			ClientError:   formatErr,
			Metadata:      map[string]string{metaKey: value},
		}
	}

	return id, nil
}
