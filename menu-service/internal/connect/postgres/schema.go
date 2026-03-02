package pconn

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	createCafeTable = `
	CREATE TABLE IF NOT EXISTS cafe (
		cafe_id UUID PRIMARY KEY,
		name TEXT NOT NULL,
		address TEXT NOT NULL
	);`

	createCategoryTable = `
	CREATE TABLE IF NOT EXISTS category (
		category_id UUID PRIMARY KEY,
		cafe_id UUID NOT NULL,
		name TEXT NOT NULL,

		CONSTRAINT fk_cafe
			FOREIGN KEY (cafe_id) REFERENCES cafe(cafe_id) ON DELETE CASCADE
	);`

	createMenuItemTable = `
	CREATE TABLE IF NOT EXISTS menu_item (
		item_id UUID PRIMARY KEY,
		cafe_id UUID NOT NULL,
		category_id UUID NOT NULL,
		s3_key TEXT NOT NULL,
		name TEXT NOT NULL,
		base_price NUMERIC(15, 4) NOT NULL,
		base_volume INT NOT NULL,

		CONSTRAINT fk_cafe
			FOREIGN KEY (cafe_id) REFERENCES cafe(cafe_id) ON DELETE CASCADE,

		CONSTRAINT fk_category
			FOREIGN KEY (category_id) REFERENCES category(category_id) ON DELETE CASCADE,

		CONSTRAINT uk_menu_item_name
        	UNIQUE (cafe_id, name)
	);`

	createSizeTable = `
	CREATE TABLE IF NOT EXISTS size (
		size_id UUID PRIMARY KEY,
		item_id UUID NOT NULL,
		name TEXT NOT NULL,
		volume INT NOT NULL,
		price_diff NUMERIC(15, 4) NOT NULL,

		CONSTRAINT fk_item
			FOREIGN KEY (item_id) REFERENCES menu_item(item_id) ON DELETE CASCADE
	);`

	createToppingTable = `
	CREATE TABLE IF NOT EXISTS topping (
		topping_id UUID PRIMARY KEY,
		category_id UUID NOT NULL,
		subcategory TEXT NOT NULL,
		s3_key TEXT NOT NULL,
		name TEXT NOT NULL,
		extra_price NUMERIC(15, 4) NOT NULL,
		
		CONSTRAINT fk_category
			FOREIGN KEY (category_id) REFERENCES category(category_id) ON DELETE CASCADE,

		CONSTRAINT uk_topping_name
        	UNIQUE (category_id, name)
	);`
)

func ensureSchema(ctx context.Context, pool *pgxpool.Pool) error {

	if _, err := pool.Exec(ctx, createCafeTable); err != nil {
		return err
	}

	if _, err := pool.Exec(ctx, createCategoryTable); err != nil {
		return err
	}

	if _, err := pool.Exec(ctx, createMenuItemTable); err != nil {
		return err
	}

	if _, err := pool.Exec(ctx, createSizeTable); err != nil {
		return err
	}

	if _, err := pool.Exec(ctx, createToppingTable); err != nil {
		return err
	}

	return nil
}
