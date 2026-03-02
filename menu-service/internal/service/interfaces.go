package service

import (
	"context"
	"menu-service/internal/dto"

	"github.com/google/uuid"
)

type MenuService interface {
	Menu(context.Context, *uuid.UUID) ([]dto.MenuItemResponse, error)
	MenuItemByID(context.Context, *uuid.UUID) (*dto.MenuItemResponse, error)
	Categories(context.Context, *uuid.UUID) ([]dto.MenuCategoryResponse, error)
	Toppings(context.Context, *uuid.UUID) (map[dto.CategoryName]dto.SubcategoryMap, error)
	ToppingByID(context.Context, *uuid.UUID) (*dto.ToppingResponse, error)
	SizeByID(context.Context, *uuid.UUID) (*dto.MenuItemSizeResponse, error)
	CreateMenuItem(context.Context, *dto.MenuItemUpload) (*uuid.UUID, error)
	CreateTopping(context.Context, *dto.ToppingUpload) (*uuid.UUID, error)

	CreateCafe(context.Context, *dto.CafeUpload) (*uuid.UUID, error)
}
