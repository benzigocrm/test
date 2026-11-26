package postgres

import (
	"context"
	"fmt"

	"bakery_bot/internal/models"

	"github.com/jackc/pgx/v5"
)

const historyColumns = `delivery_number, task_id, action, author, old_status, new_status, changed_at`

type History struct {
	db *DB
}

func NewHistory(db *DB) *History {
	return &History{db: db}
}

func (s *History) Add(ctx context.Context, r models.HistoryRecord) error {
	_, err := s.db.conn(ctx).Exec(ctx, `
		INSERT INTO delivery_history (delivery_number, task_id, action, author, old_status, new_status)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		r.DeliveryNumber, r.TaskID, r.Action, r.Author, r.OldStatus, r.NewStatus)
	if err != nil {
		return fmt.Errorf("failed to add history: %w", err)
	}

	return nil
}

func (s *History) List(ctx context.Context, number string) ([]models.HistoryRecord, error) {
	rows, err := s.db.conn(ctx).Query(ctx,
		`SELECT `+historyColumns+` FROM delivery_history WHERE delivery_number = $1 ORDER BY id`, number)
	if err != nil {
		return nil, fmt.Errorf("failed to list history: %w", err)
	}
	defer rows.Close()

	items := []models.HistoryRecord{}
	for rows.Next() {
		r, err := scanHistory(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan history: %w", err)
		}
		items = append(items, r)
	}

	return items, rows.Err()
}

// Last returns nil when the delivery has no history.
func (s *History) Last(ctx context.Context, number string) (*models.HistoryRecord, error) {
	rows, err := s.db.conn(ctx).Query(ctx,
		`SELECT `+historyColumns+` FROM delivery_history WHERE delivery_number = $1 ORDER BY id DESC`, number)
	if err != nil {
		return nil, fmt.Errorf("failed to find last change: %w", err)
	}

	if !rows.Next() {
		return nil, rows.Err()
	}

	r, err := scanHistory(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to scan history: %w", err)
	}

	return &r, nil
}

func scanHistory(row pgx.Row) (models.HistoryRecord, error) {
	var r models.HistoryRecord
	err := row.Scan(&r.DeliveryNumber, &r.TaskID, &r.Action, &r.Author, &r.OldStatus, &r.NewStatus, &r.ChangedAt)

	return r, err
}
