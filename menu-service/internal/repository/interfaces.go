package repository

import (
	"context"

	"menu-service/internal/entity"

	"github.com/google/uuid"
)

type MenuRepository interface {
	Menu(context.Context, *uuid.UUID) ([]entity.MenuItem, error)
	MenuItemByID(context.Context, *uuid.UUID) (*entity.MenuItem, error)
	Categories(context.Context, *uuid.UUID) ([]entity.MenuCategory, error)
	Sizes(context.Context, *uuid.UUID) ([]entity.MenuItemSize, error)
	SizeByID(context.Context, *uuid.UUID) (*entity.MenuItemSize, error)
	Toppings(context.Context, *uuid.UUID) ([]entity.Topping, error)
	ToppingByID(context.Context, *uuid.UUID) (*entity.Topping, error)
	CreateCategory(context.Context, *entity.MenuCategory) error
	CreateMenuItem(context.Context, *entity.MenuItem) error
	CreateItemSizes(context.Context, []entity.MenuItemSize) error
	CreateTopping(context.Context, *entity.Topping) error

	CreateCafe(context.Context, *entity.Cafe) error
}

type BinaryRepository interface {
	DownloadURL(string, string) string
	UploadItemPhoto(context.Context, string, []byte) error
}
