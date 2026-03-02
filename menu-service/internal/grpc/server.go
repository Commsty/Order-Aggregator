package grpcsrv

import (
	"context"
	"fmt"
	"log/slog"
	apperr "menu-service/internal/error"
	"menu-service/internal/service"
	pb "menu-service/pb/menu"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type serverAPI struct {
	pb.UnimplementedMenuServiceServer
	service service.MenuService
	log     *slog.Logger
}

func Register(
	gRPC *grpc.Server,
	service service.MenuService,
	log *slog.Logger,
) {
	pb.RegisterMenuServiceServer(gRPC, &serverAPI{
		service: service,
		log:     log,
	})
}

func (s *serverAPI) GetMenuItemByID(
	ctx context.Context,
	req *pb.GetMenuItemByIDRequest,
) (*pb.GetMenuItemByIDResponse, error) {
	const op = "grpcsrv.GetMenuItemByID"

	itemID, _ := uuid.Parse(req.ItemId)

	item, err := s.service.MenuItemByID(ctx, &itemID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, status.Error(codes.Internal, "internal server error")
	}

	errOut := &apperr.AppErr{
		Group: apperr.InternalGroup,
		Err:   err,
	}

	return &pb.GetMenuItemByIDResponse{
		Item: &pb.MenuItem{
			Name:      item.Name,
			BasePrice: item.BasePrice.String(),
		},
	}, errOut.ToGRPC()
}

func (s *serverAPI) GetMenu(
	ctx context.Context,
	req *pb.GetMenuRequest,
) (*pb.GetMenuResponse, error) {
	const op = "grpcsrv.GetMenu"

	cafeID, _ := uuid.Parse(req.CafeId)

	menu, err := s.service.Menu(ctx, &cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return mapMenu(menu), nil
}

func (s *serverAPI) GetCategories(
	ctx context.Context,
	req *pb.GetCategoriesRequest,
) (*pb.GetCategoriesResponse, error) {
	const op = "grpcsrv.GetCategories"

	cafeID, _ := uuid.Parse(req.CafeId)

	categories, err := s.service.Categories(ctx, &cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return mapCategories(categories), nil
}

func (s *serverAPI) GetToppings(
	ctx context.Context,
	req *pb.GetToppingsRequest,
) (*pb.GetToppingsResponse, error) {
	const op = "grpcsrv.GetToppings"

	cafeID, _ := uuid.Parse(req.CafeId)

	toppings, err := s.service.Toppings(ctx, &cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	s.log.Debug("toppings from service", "toppings", toppings)
	return mapToppings(toppings), nil
}

func (s *serverAPI) GetToppingByID(
	ctx context.Context,
	req *pb.GetToppingByIDRequest,
) (*pb.GetToppingByIDResponse, error) {
	const op = "grpcsrv.GetToppingByID"

	toppingID, _ := uuid.Parse(req.ToppingId)

	topping, err := s.service.ToppingByID(ctx, &toppingID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &pb.GetToppingByIDResponse{
		Topping: &pb.Topping{
			Name:       topping.Name,
			ExtraPrice: topping.ExtraPrice.String(),
		},
	}, nil
}

func (s *serverAPI) GetSizeByID(
	ctx context.Context,
	req *pb.GetSizeByIDRequest,
) (*pb.GetSizeByIDResponse, error) {
	const op = "grpcsrv.GetSizeByID"

	sizeID, _ := uuid.Parse(req.SizeId)

	size, err := s.service.SizeByID(ctx, &sizeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &pb.GetSizeByIDResponse{
		Size: &pb.MenuItemSize{
			SizeName:  size.Name,
			PriceDiff: size.PriceDifference.String(),
		},
	}, nil
}

func (s *serverAPI) CreateMenuItem(
	ctx context.Context,
	req *pb.CreateMenuItemRequest,
) (*pb.CreateMenuItemResponse, error) {
	const op = "grpcsrv.CreateMenuItem"

	if err := validatePostMenu(req.Item); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	itemDTO := mapMenuItemUpload(req.Item)

	itemID, err := s.service.CreateMenuItem(ctx, itemDTO)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &pb.CreateMenuItemResponse{
		ItemId: itemID.String(),
	}, nil
}

func (s *serverAPI) CreateCafe(
	ctx context.Context,
	req *pb.CreateCafeRequest,
) (*pb.CreateCafeResponse, error) {
	const op = "grpcsrv.CreateCafe"

	if req.Cafe.Name == "" {
		err := fmt.Errorf("name not set")
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	cafeDTO := mapCafeUpload(req.Cafe)

	cafeID, err := s.service.CreateCafe(ctx, cafeDTO)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &pb.CreateCafeResponse{
		CafeId: cafeID.String(),
	}, nil
}

func (s *serverAPI) CreateTopping(
	ctx context.Context,
	req *pb.CreateToppingRequest,
) (*pb.CreateToppingResponse, error) {
	const op = "grpcsrv.CreateTopping"

	err := validatePostTopping(req.Topping)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	toppingDTO := mapToppingUpload(req.Topping)

	topID, err := s.service.CreateTopping(ctx, toppingDTO)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &pb.CreateToppingResponse{
		ToppingId: topID.String(),
	}, nil
}
