DROP INDEX IF EXISTS orders_customer_full_name_idx;
ALTER TABLE orders DROP COLUMN IF EXISTS customer_full_name;
