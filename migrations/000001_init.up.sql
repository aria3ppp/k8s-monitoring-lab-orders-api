CREATE TABLE IF NOT EXISTS orders (
    id uuid PRIMARY KEY,
    customer_name text NOT NULL,
    amount_cents bigint NOT NULL CHECK (amount_cents > 0),
    currency varchar(3) NOT NULL DEFAULT 'USD',
    status text NOT NULL DEFAULT 'created',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS orders_created_at_idx ON orders (created_at DESC);
CREATE INDEX IF NOT EXISTS orders_customer_name_idx ON orders (customer_name);
