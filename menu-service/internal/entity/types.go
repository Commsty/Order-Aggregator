package entity

import (
	"github.com/google/uuid"
	"github.com/tarantool/go-tarantool/decimal"
)

type Cafe struct {
	CafeID  *uuid.UUID
	Name    string
	Address string
}

type MenuItem struct {
	MenuItemID *uuid.UUID
	CafeID     *uuid.UUID
	CategoryID *uuid.UUID
	S3Key      string
	Name       string
	BasePrice  *decimal.Decimal
	BaseVolume int32
}

type MenuCategory struct {
	CategoryID *uuid.UUID
	CafeID     *uuid.UUID
	Name       string
}

type MenuItemSize struct {
	SizeID          *uuid.UUID
	MenuItemID      *uuid.UUID
	Name            string
	Volume          int32
	PriceDifference *decimal.Decimal
}

type Topping struct {
	ToppingID   *uuid.UUID
	CategoryID  *uuid.UUID
	Subcategory string
	S3Key       string
	Name        string
	ExtraPrice  *decimal.Decimal
}
