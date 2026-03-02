package grpcsrv

import (
	"fmt"
	pb "menu-service/pb/menu"

	"github.com/google/uuid"
	"github.com/tarantool/go-tarantool/decimal"
)

func validatePostMenu(item *pb.MenuItemUpload) error {
	if item.CafeId == "" {
		return fmt.Errorf("cafe id not set")
	}
	if _, err := uuid.Parse(item.CafeId); err != nil {
		return fmt.Errorf("incorrect cafe id format")
	}
	if item.Name == "" {
		return fmt.Errorf("name not set")
	}
	if item.Category == "" {
		return fmt.Errorf("category not set")
	}
	if item.BasePrice == "" {
		return fmt.Errorf("base price not set")
	}
	if num, err := decimal.NewDecimalFromString(item.BasePrice); err != nil || !num.IsPositive() {
		return fmt.Errorf("incorrect base price")
	}
	if item.BaseVolume == 0 {
		return fmt.Errorf("base volume not set")
	}
	if item.BaseVolume < 0 {
		return fmt.Errorf("incorrect base volume")
	}

	return nil
}

func validatePostTopping(top *pb.ToppingUpload) error {
	if top.CategoryId == "" {
		return fmt.Errorf("category id not set")
	}
	if _, err := uuid.Parse(top.CategoryId); err != nil {
		return fmt.Errorf("incorrect category id format")
	}
	if top.Name == "" {
		return fmt.Errorf("name not set")
	}
	if top.Subcategory == "" {
		return fmt.Errorf("subcategory not set")
	}
	if top.ExtraPrice == "" {
		return fmt.Errorf("extra price not set")
	}
	if price, err := decimal.NewDecimalFromString(top.ExtraPrice); err != nil || !price.IsPositive() {
		return fmt.Errorf("incorrect extra price")
	}

	return nil
}
