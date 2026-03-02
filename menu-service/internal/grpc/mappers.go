package grpcsrv

import (
	"menu-service/internal/dto"
	pb "menu-service/pb/menu"

	"github.com/google/uuid"
	"github.com/tarantool/go-tarantool/decimal"
)

func mapMenu(menu []dto.MenuItemResponse) *pb.GetMenuResponse {
	resp := &pb.GetMenuResponse{
		Items: make([]*pb.MenuItem, len(menu)),
	}

	for idx, item := range menu {

		sizes := make([]*pb.MenuItemSize, len(item.Sizes))
		for idx, s := range item.Sizes {
			sizes[idx] = &pb.MenuItemSize{
				SizeId:    s.SizeID.String(),
				SizeName:  s.Name,
				Volume:    s.Volume,
				PriceDiff: s.PriceDifference.String(),
			}
		}

		resp.Items[idx] = &pb.MenuItem{
			MenuItemId: item.MenuItemID.String(),
			CafeId:     item.CafeID.String(),
			Name:       item.Name,
			Category: &pb.MenuCategory{
				CategoryId: item.Category.CategoryID.String(),
				Name:       item.Category.Name,
			},
			BasePrice:    item.BasePrice.String(),
			BaseVolume:   item.BaseVolume,
			Sizes:        sizes,
			ImageUrl:     item.ImageURL,
			BaseImageUrl: item.BaseImageURL,
		}
	}

	return resp
}

func mapCategories(categories []dto.MenuCategoryResponse) *pb.GetCategoriesResponse {
	resp := &pb.GetCategoriesResponse{
		Categories: make([]*pb.MenuCategory, len(categories)),
	}

	for i, c := range categories {
		resp.Categories[i] = &pb.MenuCategory{
			CategoryId: c.CategoryID.String(),
			Name:       c.Name,
		}
	}

	return resp
}

func mapToppings(toppings map[dto.CategoryName]dto.SubcategoryMap) *pb.GetToppingsResponse {
	resp := &pb.GetToppingsResponse{
		Toppings: make(map[string]*pb.ToppingSubcategoryMap, len(toppings)),
	}

	for mainName, subcategoryMap := range toppings {

		subMap := &pb.ToppingSubcategoryMap{
			SubcategoryMap: make(map[string]*pb.ToppingList, len(subcategoryMap)),
		}

		for subName, toppSlice := range subcategoryMap {
			repTopps := &pb.ToppingList{
				Toppings: make([]*pb.Topping, len(toppSlice)),
			}

			for idx, t := range toppSlice {
				repTopps.Toppings[idx] = &pb.Topping{
					ToppingId:  t.ToppingID.String(),
					ImageUrl:   t.ImageURL,
					Name:       t.Name,
					ExtraPrice: t.ExtraPrice.String(),
				}
			}

			subMap.SubcategoryMap[subName] = repTopps
		}

		resp.Toppings[mainName] = subMap
	}

	return resp
}

func mapMenuItemUpload(item *pb.MenuItemUpload) *dto.MenuItemUpload {

	sizes := make([]dto.MenuItemSizeUpload, len(item.ExtraSizes))
	for idx, size := range item.ExtraSizes {
		diff, _ := decimal.NewDecimalFromString(size.PriceDiff)
		sizes[idx] = dto.MenuItemSizeUpload{
			Name:            size.SizeName,
			Volume:          size.Volume,
			PriceDifference: diff,
		}
	}

	basePrice, _ := decimal.NewDecimalFromString(item.BasePrice)
	cafeID, _ := uuid.Parse(item.CafeId)
	itemDTO := &dto.MenuItemUpload{
		CafeID:     &cafeID,
		Name:       item.Name,
		Category:   item.Category,
		BasePrice:  basePrice,
		BaseVolume: item.BaseVolume,
		Sizes:      sizes,
		Photo:      item.Photo,
	}

	return itemDTO
}

func mapCafeUpload(cafe *pb.CafeUpload) *dto.CafeUpload {
	return &dto.CafeUpload{
		Name:    cafe.Name,
		Address: cafe.Address,
	}
}

func mapToppingUpload(top *pb.ToppingUpload) *dto.ToppingUpload {
	categoryID, _ := uuid.Parse(top.CategoryId)
	extraPrice, _ := decimal.NewDecimalFromString(top.ExtraPrice)
	return &dto.ToppingUpload{
		CategoryID:  &categoryID,
		Name:        top.Name,
		Subcategory: top.Subcategory,
		ExtraPrice:  extraPrice,
	}
}
