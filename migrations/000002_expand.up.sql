-- Expand step: additive and safe while v1 is serving.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_full_name text;

CREATE INDEX IF NOT EXISTS orders_customer_full_name_idx ON orders (customer_full_name);
