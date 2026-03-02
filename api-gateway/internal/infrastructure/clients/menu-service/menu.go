package menusrv

import (
	cafedto "api-gateway/internal/application/dto/cafe"
	menudto "api-gateway/internal/application/dto/menu"
	pb "api-gateway/pb/menu"
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const reqTimeLimit = 7 * time.Second

type MenuClient struct {
	client pb.MenuServiceClient
	log    *slog.Logger
}

func NewMenuClient(
	address string,
	log *slog.Logger,
) *MenuClient {

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}

	return &MenuClient{
		client: pb.NewMenuServiceClient(conn),
		log:    log,
	}
}

func (m *MenuClient) Menu(cafeID *uuid.UUID) ([]*pb.MenuItem, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	req := &pb.GetMenuRequest{
		CafeId: cafeID.String(),
	}

	resp, err := m.client.GetMenu(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.Items, nil
}

func (m *MenuClient) Categories(cafeID *uuid.UUID) ([]*pb.MenuCategory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	req := &pb.GetCategoriesRequest{
		CafeId: cafeID.String(),
	}

	resp, err := m.client.GetCategories(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.Categories, nil
}

func (m *MenuClient) Toppings(cafeID *uuid.UUID) (map[string]*pb.ToppingSubcategoryMap, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	req := &pb.GetToppingsRequest{
		CafeId: cafeID.String(),
	}

	resp, err := m.client.GetToppings(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.Toppings, nil
}

func (m *MenuClient) CreateCafe(r *cafedto.CafeCreationRequest) (*cafedto.CafeCreationResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	req := &pb.CreateCafeRequest{
		Cafe: &pb.CafeUpload{
			Name:    r.Name,
			Address: r.Address,
		},
	}

	resp, err := m.client.CreateCafe(ctx, req)
	if err != nil {
		return nil, err
	}

	return &cafedto.CafeCreationResponse{
		CafeID: resp.CafeId,
	}, nil
}

func (m *MenuClient) CreateMenuItem(r *menudto.MenuItemCreationRequest) (*menudto.MenuItemCreationResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	extraSizes := make([]*pb.MenuItemSize, len(r.Sizes))
	for idx, s := range r.Sizes {
		extraSizes[idx] = &pb.MenuItemSize{
			SizeName:  s.Name,
			Volume:    s.Volume,
			PriceDiff: s.PriceDifference,
		}
	}

	req := &pb.CreateMenuItemRequest{
		Item: &pb.MenuItemUpload{
			CafeId:     r.CafeID,
			Name:       r.Name,
			Category:   r.Category,
			BasePrice:  r.BasePrice,
			BaseVolume: r.BaseVolume,
			ExtraSizes: extraSizes,
			Photo:      r.Photo,
		},
	}

	resp, err := m.client.CreateMenuItem(ctx, req)
	if err != nil {
		return nil, err
	}

	return &menudto.MenuItemCreationResponse{
		ItemID: resp.ItemId,
	}, nil
}

func (m *MenuClient) CreateTopping(r *menudto.ToppingCreationRequest) (*menudto.ToppingCreationResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), reqTimeLimit)
	defer cancel()

	req := &pb.CreateToppingRequest{
		Topping: &pb.ToppingUpload{
			CategoryId:  r.CategoryID,
			Name:        r.Name,
			Subcategory: r.Subcategory,
			ExtraPrice:  r.ExtraPrice,
		},
	}

	resp, err := m.client.CreateTopping(ctx, req)
	if err != nil {
		return nil, err
	}

	return &menudto.ToppingCreationResponse{
		ToppingID: resp.ToppingId,
	}, nil
}
