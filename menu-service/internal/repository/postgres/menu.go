package postgres

import (
	"context"
	"log/slog"
	"menu-service/internal/entity"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tarantool/go-tarantool/decimal"
)

type menuRepository struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

func NewMenuRepository(db *pgxpool.Pool, log *slog.Logger) *menuRepository {
	return &menuRepository{
		db:  db,
		log: log,
	}
}

func (r menuRepository) Menu(ctx context.Context, cafeID *uuid.UUID) ([]entity.MenuItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx,
		`
		SELECT m.item_id, m.category_id, m.s3_key, m.name, m.base_price, m.base_volume
		FROM menu_item m
		WHERE m.cafe_id = $1
		`,
		cafeID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menuList []entity.MenuItem
	for rows.Next() {

		var itemIDString, categoryIDString, S3Key, name,
			basePriceString string
		var baseVolume int32
		err := rows.Scan(
			&itemIDString,
			&categoryIDString,
			&S3Key,
			&name,
			&basePriceString,
			&baseVolume,
		)
		if err != nil {
			return nil, err
		}

		itemID, _ := uuid.Parse(itemIDString)
		categoryID, _ := uuid.Parse(categoryIDString)
		basePrice, _ := decimal.NewDecimalFromString(basePriceString)

		menuList = append(menuList, entity.MenuItem{
			MenuItemID: &itemID,
			CafeID:     cafeID,
			CategoryID: &categoryID,
			S3Key:      S3Key,
			Name:       name,
			BasePrice:  basePrice,
			BaseVolume: baseVolume,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return menuList, nil
}

func (r menuRepository) MenuItemByID(ctx context.Context, itemID *uuid.UUID) (*entity.MenuItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var item entity.MenuItem
	var basePriceString string
	err := r.db.QueryRow(ctx,
		`
		SELECT m.name, m.base_price
		FROM menu_item m
		WHERE m.item_id = $1
		`, itemID.String()).Scan(&item.Name, &basePriceString)
	if err != nil {
		return nil, err
	}

	basePrice, _ := decimal.NewDecimalFromString(basePriceString)
	item.BasePrice = basePrice

	return &item, nil
}

func (r menuRepository) Categories(ctx context.Context, cafeID *uuid.UUID) ([]entity.MenuCategory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx,
		`
		SELECT c.category_id, c.name
		FROM category c
		WHERE c.cafe_id = $1
		`,
		cafeID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]entity.MenuCategory, 0)
	for rows.Next() {

		var categoryIDString, name string
		err := rows.Scan(
			&categoryIDString,
			&name,
		)
		if err != nil {
			return nil, err
		}

		categoryID, _ := uuid.Parse(categoryIDString)

		categories = append(categories, entity.MenuCategory{
			CategoryID: &categoryID,
			Name:       name,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (r menuRepository) Sizes(ctx context.Context, itemID *uuid.UUID) ([]entity.MenuItemSize, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx,
		`
		SELECT s.size_id, s.name, s.volume, s.price_diff
		FROM size s
		WHERE s.item_id = $1
		ORDER BY s.volume ASC
		`,
		itemID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sizes := make([]entity.MenuItemSize, 0)
	for rows.Next() {

		var sizeIDString, name, priceDiffString string
		var volume int32
		err := rows.Scan(
			&sizeIDString,
			&name,
			&volume,
			&priceDiffString,
		)
		if err != nil {
			return nil, err
		}

		sizeID, _ := uuid.Parse(sizeIDString)
		priceDiff, _ := decimal.NewDecimalFromString(priceDiffString)

		sizes = append(sizes, entity.MenuItemSize{
			SizeID:          &sizeID,
			MenuItemID:      itemID,
			Name:            name,
			Volume:          volume,
			PriceDifference: priceDiff,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sizes, nil
}

func (r menuRepository) SizeByID(ctx context.Context, sizeID *uuid.UUID) (*entity.MenuItemSize, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var size entity.MenuItemSize
	var priceDiffString string
	err := r.db.QueryRow(ctx,
		`
		SELECT s.name, s.price_diff
		FROM size s
		WHERE s.size_id = $1
		`, sizeID.String()).Scan(&size.Name, &priceDiffString)
	if err != nil {
		return nil, err
	}

	priceDiff, _ := decimal.NewDecimalFromString(priceDiffString)
	size.PriceDifference = priceDiff

	return &size, nil
}

func (r menuRepository) Toppings(ctx context.Context, categoryID *uuid.UUID) ([]entity.Topping, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx,
		`
		SELECT t.topping_id, t.subcategory, t.s3_key, t.name, t.extra_price
		FROM topping t
		WHERE t.category_id = $1
		`,
		categoryID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	toppings := make([]entity.Topping, 0)
	for rows.Next() {

		var toppingIDString, subcategory, S3Key, name, extraPriceString string
		err := rows.Scan(
			&toppingIDString,
			&subcategory,
			&S3Key,
			&name,
			&extraPriceString,
		)
		if err != nil {
			return nil, err
		}

		toppingID, _ := uuid.Parse(toppingIDString)
		extraPrice, _ := decimal.NewDecimalFromString(extraPriceString)

		toppings = append(toppings, entity.Topping{
			ToppingID:   &toppingID,
			CategoryID:  categoryID,
			Subcategory: subcategory,
			S3Key:       S3Key,
			Name:        name,
			ExtraPrice:  extraPrice,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return toppings, nil
}

func (r menuRepository) ToppingByID(ctx context.Context, toppingID *uuid.UUID) (*entity.Topping, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var topping entity.Topping
	var extraPriceString string
	err := r.db.QueryRow(ctx,
		`
		SELECT t.name, t.extra_price
		FROM topping t
		WHERE t.topping_id = $1
		`, toppingID.String()).Scan(&topping.Name, &extraPriceString)
	if err != nil {
		return nil, err
	}

	extraPrice, _ := decimal.NewDecimalFromString(extraPriceString)
	topping.ExtraPrice = extraPrice

	return &topping, nil
}

func (r menuRepository) CreateCategory(ctx context.Context, category *entity.MenuCategory) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := r.db.Exec(ctx,
		`
		INSERT INTO category(category_id, cafe_id, name)
		VALUES ($1, $2, $3)
		`,
		category.CategoryID.String(),
		category.CafeID.String(),
		category.Name)
	if err != nil {
		return err
	}

	return nil
}

func (r menuRepository) CreateItemSizes(ctx context.Context, sizes []entity.MenuItemSize) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	for _, s := range sizes {
		_, err := r.db.Exec(ctx,
			`
			INSERT INTO size(size_id, item_id, name, volume, price_diff)
			VALUES ($1, $2, $3, $4, $5)
			`,
			s.SizeID.String(),
			s.MenuItemID.String(),
			s.Name,
			s.Volume,
			s.PriceDifference.String())
		if err != nil {
			return err
		}
	}

	return nil
}

func (r menuRepository) CreateMenuItem(ctx context.Context, item *entity.MenuItem) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := r.db.Exec(ctx,
		`
		INSERT INTO menu_item(item_id, cafe_id, category_id, s3_key, name, base_price, base_volume)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		`,
		item.MenuItemID.String(),
		item.CafeID.String(),
		item.CategoryID.String(),
		item.S3Key,
		item.Name,
		item.BasePrice.String(),
		item.BaseVolume,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r menuRepository) CreateTopping(ctx context.Context, top *entity.Topping) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := r.db.Exec(ctx,
		`
		INSERT INTO topping(topping_id, category_id, subcategory, s3_key, name, extra_price)
		VALUES ($1, $2, $3, $4, $5, $6)
		`,
		top.ToppingID.String(),
		top.CategoryID.String(),
		top.Subcategory,
		top.S3Key,
		top.Name,
		top.ExtraPrice.String(),
	)

	if err != nil {
		return err
	}

	return nil
}

func (r menuRepository) CreateCafe(ctx context.Context, cafe *entity.Cafe) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := r.db.Exec(ctx,
		`
		INSERT INTO cafe(cafe_id, name, address)
		VALUES ($1, $2, $3)
		`,
		cafe.CafeID.String(),
		cafe.Name,
		cafe.Address)
	if err != nil {
		return err
	}

	return nil
}
