package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Order struct {
	ID           uuid.UUID
	CustomerName string
	AmountCents  int64
	Currency     string
	Status       string
	CreatedAt    time.Time
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// CreateV1 writes only customer_name so old pods still work during migration.
func (s *Store) CreateV1(ctx context.Context, customer string, amount int64, currency string) (Order, error) {
	const q = `
		INSERT INTO orders (id, customer_name, amount_cents, currency)
		VALUES ($1, $2, $3, $4)
		RETURNING id, customer_name, amount_cents, currency, status, created_at`

	var o Order
	err := s.pool.QueryRow(ctx, q, uuid.New(), customer, amount, currency).
		Scan(&o.ID, &o.CustomerName, &o.AmountCents, &o.Currency, &o.Status, &o.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("create order v1: %w", err)
	}
	return o, nil
}

// CreateV2 writes both columns. Safe for v1 rollback and concurrent backfill.
func (s *Store) CreateV2(ctx context.Context, customer string, amount int64, currency string) (Order, error) {
	const q = `
		INSERT INTO orders (id, customer_name, customer_full_name, amount_cents, currency)
		VALUES ($1, $2, $2, $3, $4)
		RETURNING id, customer_name, amount_cents, currency, status, created_at`

	var o Order
	err := s.pool.QueryRow(ctx, q, uuid.New(), customer, amount, currency).
		Scan(&o.ID, &o.CustomerName, &o.AmountCents, &o.Currency, &o.Status, &o.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("create order v2: %w", err)
	}
	return o, nil
}

func (s *Store) ListV1(ctx context.Context, search string, limit int) ([]Order, error) {
	const q = `
		SELECT id, customer_name, amount_cents, currency, status, created_at
		FROM orders
		WHERE ($1 = '' OR customer_name ILIKE '%' || $1 || '%')
		ORDER BY created_at DESC
		LIMIT $2`

	return s.list(ctx, q, search, limit)
}

func (s *Store) ListV2(ctx context.Context, search string, limit int) ([]Order, error) {
	const q = `
		SELECT id, COALESCE(customer_full_name, customer_name) AS customer_name,
		       amount_cents, currency, status, created_at
		FROM orders
		WHERE ($1 = '' OR COALESCE(customer_full_name, customer_name) ILIKE '%' || $1 || '%')
		ORDER BY created_at DESC
		LIMIT $2`

	return s.list(ctx, q, search, limit)
}

func (s *Store) list(ctx context.Context, query, search string, limit int) ([]Order, error) {
	rows, err := s.pool.Query(ctx, query, search, limit)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0, limit)
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.AmountCents, &o.Currency, &o.Status, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}
	return orders, nil
}
