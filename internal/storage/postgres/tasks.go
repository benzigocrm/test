package postgres

import (
	"context"
	"fmt"
)

// Tasks remembers which messages of which source have already been applied.
type Tasks struct {
	db *DB
}

func NewTasks(db *DB) *Tasks {
	return &Tasks{db: db}
}

func (s *Tasks) MarkProcessed(ctx context.Context, source, taskID string) error {
	_, err := s.db.conn(ctx).Exec(ctx,
		`INSERT INTO processed_tasks (source, task_id) VALUES ($1, $2)`, source, taskID)
	if err != nil {
		return fmt.Errorf("failed to mark task as processed: %w", err)
	}

	return nil
}
