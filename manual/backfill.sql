-- Idempotent, batched backfill. Run repeatedly until it reports 0 rows.
WITH batch AS (
    SELECT id
    FROM orders
    WHERE customer_full_name IS NULL
    LIMIT 1000
)
UPDATE orders o
SET customer_full_name = o.customer_name
FROM batch b
WHERE o.id = b.id;
