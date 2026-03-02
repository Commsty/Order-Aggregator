package dto

import (
	"github.com/google/uuid"
	"github.com/tarantool/go-tarantool/decimal"
)

type MenuItemResponse struct {
	MenuItemID   *uuid.UUID
	CafeID       *uuid.UUID
	Name         string
	Category     *MenuCategoryResponse
	BasePrice    *decimal.Decimal
	BaseVolume   int32
	Sizes        []MenuItemSizeResponse
	ImageURL     string
	BaseImageURL string
}

type CategoryName = string
type SubcategoryName = string
type SubcategoryMap = map[SubcategoryName][]ToppingResponse

type MenuCategoryResponse struct {
	CategoryID *uuid.UUID
	Name       string
}

type MenuItemSizeResponse struct {
	SizeID          *uuid.UUID
	Name            string
	Volume          int32
	PriceDifference *decimal.Decimal
}

type ToppingResponse struct {
	ToppingID  *uuid.UUID
	ImageURL   string
	Name       string
	ExtraPrice *decimal.Decimal
}

type MenuItemSizeUpload struct {
	Name            string
	Volume          int32
	PriceDifference *decimal.Decimal
}

type MenuItemUpload struct {
	CafeID     *uuid.UUID
	Name       string
	Category   string
	BasePrice  *decimal.Decimal
	BaseVolume int32
	Sizes      []MenuItemSizeUpload
	Photo      []byte
}

type CafeUpload struct {
	Name    string
	Address string
}

type ToppingUpload struct {
	CategoryID  *uuid.UUID
	Name        string
	Subcategory string
	ExtraPrice  *decimal.Decimal
}
