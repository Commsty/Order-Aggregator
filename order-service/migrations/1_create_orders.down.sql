-- Drop indexes
DROP INDEX IF EXISTS idx_orders_cafe_id;
DROP INDEX IF EXISTS idx_orders_user_id;

-- Drop trigger and function
DROP TRIGGER IF EXISTS orders_updated_at ON orders;
DROP FUNCTION IF EXISTS set_updated_at_on_status_change();

-- Drop table
DROP TABLE IF EXISTS orders;
