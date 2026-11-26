// Package processor is the pipeline: IN file → task → OUT file.
package processor

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
	"bakery_bot/internal/pkg/sl"
	"bakery_bot/internal/services/delivery"
)

type Files interface {
	List() ([]string, error)
	Read(name string) ([]byte, error)
	Archive(name string) error
	Quarantine(name string) error
	WriteResult(inName string, body []byte) error
}

type Deliveries interface {
	Apply(ctx context.Context, task models.DeliveryTask) (models.Delivery, error)
}

type Processor struct {
	log        *slog.Logger
	files      Files
	deliveries Deliveries
}

func New(log *slog.Logger, files Files, deliveries Deliveries) *Processor {
	return &Processor{log: log, files: files, deliveries: deliveries}
}

// Run polls the inbound folder until ctx is done. Files are processed one at a time.
func (p *Processor) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		p.RunOnce(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Processor) RunOnce(ctx context.Context) {
	names, err := p.files.List()
	if err != nil {
		p.log.Error("failed to list files", sl.Error(err))
		return
	}

	for _, name := range names {
		if ctx.Err() != nil {
			return
		}

		log := p.log.With("file", name)
		if err := p.process(ctx, log, name); err != nil {
			log.Error("file left in inbound for a retry", sl.Error(err))
		}
	}
}

// process returns an error only for a technical failure: the file then stays in inbound.
func (p *Processor) process(ctx context.Context, log *slog.Logger, name string) error {
	body, err := p.files.Read(name)
	if err != nil {
		return err
	}

	var task models.DeliveryTask
	if err := xml.Unmarshal(body, &task); err != nil {
		log.Warn("unreadable file", sl.Error(err))
		result := newResult(task)
		result.Status = models.ResultRejected
		result.Reason = "unreadable file: " + err.Error()
		if err := p.writeResult(name, result); err != nil {
			return err
		}

		return p.files.Quarantine(name)
	}

	result, err := p.handle(ctx, task)
	if err != nil {
		return err
	}

	// The result goes first: if archiving fails, the retry is answered as a duplicate.
	if err := p.writeResult(name, result); err != nil {
		return err
	}
	log.Info("task processed", "task_id", task.TaskID, "type", task.Type, "result", result.Status, "reason", result.Reason)

	return p.files.Archive(name)
}

// handle turns a business error into a rejection and returns a technical one.
func (p *Processor) handle(ctx context.Context, task models.DeliveryTask) (models.TaskResult, error) {
	var (
		current models.Delivery
		err     error
	)

	if err := delivery.Validate(task); err == nil {
		current, err = p.deliveries.Apply(ctx, task)
	}

	result := newResult(task)
	switch {
	case err == nil:
		result.Status = models.ResultAccepted
		result.DeliveryStatus = current.Status
	case errors.Is(err, delivery.ErrDuplicate):
		result.Status = models.ResultDuplicate
		result.Reason = err.Error()
	case apperr.As(err) != nil:
		result.Status = models.ResultRejected
		result.Reason = err.Error()
	default:
		return result, err
	}

	return result, nil
}

func (p *Processor) writeResult(name string, result models.TaskResult) error {
	body, err := xml.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}

	return p.files.WriteResult(name, append([]byte(xml.Header), body...))
}

func newResult(task models.DeliveryTask) models.TaskResult {
	return models.TaskResult{
		TaskID:         task.TaskID,
		DeliveryNumber: task.Delivery.Number,
		ProcessedAt:    time.Now().UTC().Truncate(time.Second),
	}
}
