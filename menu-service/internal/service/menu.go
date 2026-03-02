package service

import (
	"context"
	"fmt"
	"log/slog"

	"menu-service/internal/dto"
	"menu-service/internal/entity"
	"menu-service/internal/repository"

	"github.com/google/uuid"
)

type menuService struct {
	repo    repository.MenuRepository
	binrepo repository.BinaryRepository
	log     *slog.Logger
}

func NewMenuService(
	r repository.MenuRepository,
	br repository.BinaryRepository,
	log *slog.Logger,
) *menuService {
	return &menuService{
		repo:    r,
		binrepo: br,
		log:     log,
	}
}

func (s menuService) Menu(ctx context.Context, cafeID *uuid.UUID) ([]dto.MenuItemResponse, error) {
	const op = "service.Menu"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	menuItems, err := s.repo.Menu(ctx, cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	categories, err := s.repo.Categories(ctx, cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	categoriesMap := make(map[uuid.UUID]*dto.MenuCategoryResponse, len(categories))
	for idx, elem := range categories {
		categoriesMap[*categories[idx].CategoryID] = &dto.MenuCategoryResponse{
			CategoryID: elem.CategoryID,
			Name:       elem.Name,
		}
	}

	var menuItemsResponse = make([]dto.MenuItemResponse, len(menuItems))
	for idx, item := range menuItems {

		sizes, err := s.repo.Sizes(ctx, item.MenuItemID)
		if err != nil {
			s.log.Error("op", op,
				slog.String("error", err.Error()))
			return nil, err
		}
		sizesDTO := make([]dto.MenuItemSizeResponse, len(sizes))
		for idx, elem := range sizes {
			sizesDTO[idx] = dto.MenuItemSizeResponse{
				SizeID:          elem.SizeID,
				Name:            elem.Name,
				Volume:          elem.Volume,
				PriceDifference: elem.PriceDifference,
			}
		}

		imageURL := s.binrepo.DownloadURL("menuitems", item.S3Key)

		baseImageURL := s.binrepo.DownloadURL("menuitems", item.S3Key)

		menuItemsResponse[idx] = dto.MenuItemResponse{
			MenuItemID:   item.MenuItemID,
			CafeID:       cafeID,
			Name:         item.Name,
			Category:     categoriesMap[*item.CategoryID],
			BasePrice:    item.BasePrice,
			BaseVolume:   item.BaseVolume,
			Sizes:        sizesDTO,
			ImageURL:     imageURL,
			BaseImageURL: baseImageURL,
		}
	}

	return menuItemsResponse, nil
}

func (s menuService) MenuItemByID(ctx context.Context, itemID *uuid.UUID) (*dto.MenuItemResponse, error) {
	const op = "service.MenuItemByID"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	item, err := s.repo.MenuItemByID(ctx, itemID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &dto.MenuItemResponse{
		Name:      item.Name,
		BasePrice: item.BasePrice,
	}, nil
}

func (s menuService) Categories(ctx context.Context, cafeID *uuid.UUID) ([]dto.MenuCategoryResponse, error) {
	const op = "service.Categories"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	categories, err := s.repo.Categories(ctx, cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	var categoriesResponse = make([]dto.MenuCategoryResponse, len(categories))
	for idx, elem := range categories {
		categoriesResponse[idx] = dto.MenuCategoryResponse{
			CategoryID: elem.CategoryID,
			Name:       elem.Name,
		}
	}

	return categoriesResponse, nil
}

func (s menuService) Toppings(ctx context.Context, cafeID *uuid.UUID) (map[dto.CategoryName]dto.SubcategoryMap, error) {
	const op = "service.Toppings"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	categories, err := s.repo.Categories(ctx, cafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	toppingsMap := make(map[string]map[string][]dto.ToppingResponse, len(categories))
	for _, elem := range categories {

		toppings, err := s.repo.Toppings(ctx, elem.CategoryID)
		if err != nil {
			s.log.Error("op", op,
				slog.String("error", err.Error()))
			return nil, err
		}

		subcategoryMap := dto.SubcategoryMap{}
		for _, topping := range toppings {

			imageURL := s.binrepo.DownloadURL("toppings", topping.S3Key)

			subcategoryMap[topping.Subcategory] = append(subcategoryMap[topping.Subcategory],
				dto.ToppingResponse{
					ToppingID:  topping.ToppingID,
					ImageURL:   imageURL,
					Name:       topping.Name,
					ExtraPrice: topping.ExtraPrice,
				})
		}

		toppingsMap[elem.Name] = subcategoryMap
	}

	return toppingsMap, nil
}

func (s menuService) ToppingByID(ctx context.Context, toppingID *uuid.UUID) (*dto.ToppingResponse, error) {
	const op = "service.ToppingByID"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	topping, err := s.repo.ToppingByID(ctx, toppingID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &dto.ToppingResponse{
		Name:       topping.Name,
		ExtraPrice: topping.ExtraPrice,
	}, nil
}

func (s menuService) SizeByID(ctx context.Context, sizeID *uuid.UUID) (*dto.MenuItemSizeResponse, error) {
	const op = "service.SizeByID"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	size, err := s.repo.SizeByID(ctx, sizeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &dto.MenuItemSizeResponse{
		Name:            size.Name,
		PriceDifference: size.PriceDifference,
	}, nil
}

func (s menuService) CreateMenuItem(ctx context.Context, item *dto.MenuItemUpload) (*uuid.UUID, error) {
	const op = "service.CreateMenuItem"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	existingCategories, err := s.repo.Categories(ctx, item.CafeID)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	categoryExists := false
	var category *entity.MenuCategory
	for idx, c := range existingCategories {
		if c.Name == item.Category {
			category = &existingCategories[idx]
			categoryExists = true
			break
		}
	}

	if !categoryExists {
		id := uuid.New()
		category = &entity.MenuCategory{
			CategoryID: &id,
			CafeID:     item.CafeID,
			Name:       item.Category,
		}
		err := s.repo.CreateCategory(ctx, category)
		if err != nil {
			s.log.Error("op", op,
				slog.String("error", err.Error()))
			return nil, err
		}
	}

	itemID := uuid.New()
	s3Key := item.CafeID.String() + "/" + itemID.String()

	menuItem := &entity.MenuItem{
		MenuItemID: &itemID,
		CafeID:     item.CafeID,
		CategoryID: category.CategoryID,
		S3Key:      s3Key,
		Name:       item.Name,
		BasePrice:  item.BasePrice,
		BaseVolume: item.BaseVolume,
	}

	err = s.repo.CreateMenuItem(ctx, menuItem)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to create new item: %w", err)
	}

	err = s.binrepo.UploadItemPhoto(ctx, s3Key, item.Photo)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to upload photo: %w", err)
	}

	sizes := make([]entity.MenuItemSize, len(item.Sizes))
	for idx, s := range item.Sizes {
		sizeID := uuid.New()
		sizes[idx] = entity.MenuItemSize{
			SizeID:          &sizeID,
			MenuItemID:      &itemID,
			Name:            s.Name,
			Volume:          s.Volume,
			PriceDifference: s.PriceDifference,
		}
	}

	if err := s.repo.CreateItemSizes(ctx, sizes); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &itemID, nil
}

func (s menuService) CreateTopping(ctx context.Context, top *dto.ToppingUpload) (*uuid.UUID, error) {
	const op = "service.CreateTopping"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	topID := uuid.New()
	s3Key := top.CategoryID.String() + "/" + topID.String()
	topping := &entity.Topping{
		ToppingID:   &topID,
		CategoryID:  top.CategoryID,
		Subcategory: top.Subcategory,
		S3Key:       s3Key,
		Name:        top.Name,
		ExtraPrice:  top.ExtraPrice,
	}

	err := s.repo.CreateTopping(ctx, topping)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &topID, nil
}

func (s menuService) CreateCafe(ctx context.Context, cafeDto *dto.CafeUpload) (*uuid.UUID, error) {
	const op = "service.CreateCafe"

	if err := ctx.Err(); err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	cafeID := uuid.New()
	cafe := &entity.Cafe{
		CafeID:  &cafeID,
		Name:    cafeDto.Name,
		Address: cafeDto.Address,
	}

	err := s.repo.CreateCafe(ctx, cafe)
	if err != nil {
		s.log.Error("op", op,
			slog.String("error", err.Error()))
		return nil, err
	}

	return &cafeID, nil
}
