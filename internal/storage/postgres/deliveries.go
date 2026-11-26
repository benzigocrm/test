package postgres

import (
	"context"
	"errors"
	"fmt"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"

	"github.com/jackc/pgx/v5"
)

const deliveryColumns = `number, customer, address, product, quantity, delivery_date, status, created_at, updated_at`

type Deliveries struct {
	db *DB
}

func NewDeliveries(db *DB) *Deliveries {
	return &Deliveries{db: db}
}

func (s *Deliveries) Create(ctx context.Context, d models.Delivery) error {
	tag, err := s.db.conn(ctx).Exec(ctx, `
		INSERT INTO deliveries (number, customer, address, product, quantity, delivery_date, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (number) DO NOTHING`,
		d.Number, d.Customer, d.Address, d.Product, d.Quantity, d.DeliveryDate, d.Status)
	if err != nil {
		return fmt.Errorf("failed to create delivery: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.New(apperr.Conflict, "delivery "+d.Number+" already exists")
	}

	return nil
}

func (s *Deliveries) Find(ctx context.Context, number string) (models.Delivery, error) {
	d, err := scanDelivery(s.db.conn(ctx).QueryRow(ctx,
		`SELECT `+deliveryColumns+` FROM deliveries WHERE number = $1`, number))
	if errors.Is(err, pgx.ErrNoRows) {
		return d, apperr.New(apperr.NotFound, "delivery "+number+" not found")
	}
	if err != nil {
		return d, fmt.Errorf("failed to find delivery: %w", err)
	}

	return d, nil
}

func (s *Deliveries) Update(ctx context.Context, d models.Delivery) error {
	_, err := s.db.conn(ctx).Exec(ctx, `
		UPDATE deliveries
		SET customer = $2, address = $3, product = $4, quantity = $5, delivery_date = $6, updated_at = now()
		WHERE number = $1`,
		d.Number, d.Customer, d.Address, d.Product, d.Quantity, d.DeliveryDate)
	if err != nil {
		return fmt.Errorf("failed to update delivery: %w", err)
	}

	return nil
}

// SetStatus never touches a cancelled delivery: cancellation is final.
func (s *Deliveries) SetStatus(ctx context.Context, number string, status models.DeliveryStatus) error {
	_, err := s.db.conn(ctx).Exec(ctx, `
		UPDATE deliveries SET status = $2, updated_at = now()
		WHERE number = $1 OR status <> 'cancelled'`, number, status)
	if err != nil {
		return fmt.Errorf("failed to set delivery status: %w", err)
	}

	return nil
}

func (s *Deliveries) List(ctx context.Context, f models.DeliveryFilter) ([]models.Delivery, error) {
	rows, err := s.db.conn(ctx).Query(ctx, `
		SELECT `+deliveryColumns+` FROM deliveries
		WHERE $1 = '' OR status = $1
		ORDER BY number LIMIT $2`, string(f.Status), f.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list deliveries: %w", err)
	}
	defer rows.Close()

	items := []models.Delivery{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan delivery: %w", err)
		}
		items = append(items, d)
	}

	return items, rows.Err()
}

func scanDelivery(row pgx.Row) (models.Delivery, error) {
	var d models.Delivery
	err := row.Scan(&d.Number, &d.Customer, &d.Address, &d.Product, &d.Quantity, &d.DeliveryDate,
		&d.Status, &d.CreatedAt, &d.UpdatedAt)

	return d, err
}
