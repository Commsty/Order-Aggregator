package mappers

import (
	orderdto "api-gateway/internal/application/dto/order"
	pb "api-gateway/pb/order"
)

type Mapper struct{}

func NewMapper() *Mapper {
	return &Mapper{}
}

func (p *Mapper) ToCreationRequest(req *orderdto.OrderCreationRequest) *pb.CreateOrderRequest {
	grpcPositions := make([]*pb.Position, len(req.Positions))

	for i, elem := range req.Positions {

		var grpcToppings []*pb.Topping = make([]*pb.Topping, len(elem.Toppings))
		for j, top := range elem.Toppings {
			grpcToppings[j] = &pb.Topping{
				ToppingId: top.ToppingID,
				Portion:   top.Portion,
			}
		}

		grpcPositions[i] = &pb.Position{
			ItemId:   elem.MenuItemID,
			Toppings: grpcToppings,
			SizeId:   elem.SizeID,
			Quantity: elem.Quantity,
		}
	}

	return &pb.CreateOrderRequest{
		IdempotencyKey: req.IdempotencyKey,
		UserId:         req.UserID,
		CafeId:         req.CafeID,
		Positions:      grpcPositions,
	}
}

func (p *Mapper) ToCreationResponse(grpcResp *pb.CreateOrderResponse) *orderdto.OrderCreationResponse {
	return &orderdto.OrderCreationResponse{
		OrderID: grpcResp.OrderId,
	}
}
