// Package delivery holds the delivery rules. It knows nothing about files, XML or HTTP.
package delivery

import (
	"context"
	"errors"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
)

// ErrDuplicate means the task has already been applied.
var ErrDuplicate = errors.New("task has already been processed")

type Deliveries interface {
	Create(ctx context.Context, d models.Delivery) error
	Find(ctx context.Context, number string) (models.Delivery, error)
	Update(ctx context.Context, d models.Delivery) error
	SetStatus(ctx context.Context, number string, status models.DeliveryStatus) error
	List(ctx context.Context, f models.DeliveryFilter) ([]models.Delivery, error)
}

type History interface {
	Add(ctx context.Context, r models.HistoryRecord) error
	List(ctx context.Context, number string) ([]models.HistoryRecord, error)
	Last(ctx context.Context, number string) (*models.HistoryRecord, error)
}

type Tasks interface {
	IsProcessed(ctx context.Context, source, taskID string) (bool, error)
	MarkProcessed(ctx context.Context, source, taskID string) error
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	tx         Transactor
	deliveries Deliveries
	history    History
	tasks      Tasks
}

func New(tx Transactor, deliveries Deliveries, history History, tasks Tasks) *Service {
	return &Service{tx: tx, deliveries: deliveries, history: history, tasks: tasks}
}

// Apply runs a task. The change, its history record and the processed mark are one
// transaction, so a failed task leaves no trace and can be sent again.
func (s *Service) Apply(ctx context.Context, task models.DeliveryTask) (models.Delivery, error) {
	var result models.Delivery

	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		processed, err := s.tasks.IsProcessed(ctx, models.SourceERP, task.TaskID)
		if err != nil {
			return err
		}
		if processed {
			return ErrDuplicate
		}

		switch task.Type {
		case models.TaskCreate:
			err = s.create(ctx, task)
		case models.TaskUpdate:
			err = s.update(ctx, task)
		case models.TaskFreeze:
			err = s.freeze(ctx, task)
		case models.TaskCancel:
			err = s.cancel(ctx, task)
		default:
			err = apperr.New(apperr.Invalid, "unknown task type "+string(task.Type))
		}
		if err != nil {
			return err
		}

		result, err = s.deliveries.Find(ctx, task.Delivery.Number)
		if err != nil {
			return err
		}

		return s.tasks.MarkProcessed(ctx, models.SourceERP, task.TaskID)
	})

	return result, err
}

func (s *Service) List(ctx context.Context, f models.DeliveryFilter) ([]models.Delivery, error) {
	return s.deliveries.List(ctx, f)
}

func (s *Service) Get(ctx context.Context, number string) (models.DeliveryCard, error) {
	d, err := s.deliveries.Find(ctx, number)
	if err != nil {
		return models.DeliveryCard{}, err
	}

	last, err := s.history.Last(ctx, number)
	if err != nil {
		return models.DeliveryCard{}, err
	}

	return models.DeliveryCard{Delivery: d, LastChange: last}, nil
}

func (s *Service) History(ctx context.Context, number string) ([]models.HistoryRecord, error) {
	if _, err := s.deliveries.Find(ctx, number); err != nil {
		return nil, err
	}

	return s.history.List(ctx, number)
}

func (s *Service) create(ctx context.Context, task models.DeliveryTask) error {
	d := models.Delivery{
		Number:       task.Delivery.Number,
		Customer:     task.Delivery.Customer,
		Address:      task.Delivery.Address,
		Product:      task.Delivery.Product,
		Quantity:     task.Delivery.Quantity,
		DeliveryDate: task.Delivery.DeliveryDate,
		Status:       models.StatusActive,
	}
	if err := s.deliveries.Create(ctx, d); err != nil {
		return err
	}

	return s.record(ctx, task, "", models.StatusActive)
}

// update changes only the fields that are present in the task.
func (s *Service) update(ctx context.Context, task models.DeliveryTask) error {
	d, err := s.deliveries.Find(ctx, task.Delivery.Number)
	if err != nil {
		return err
	}
	if err := checkTransition(d.Status, models.StatusActive); err != nil {
		return err
	}

	if v := task.Delivery.Customer; v != "" {
		d.Customer = v
	}
	if v := task.Delivery.Address; v != "" {
		d.Address = v
	}
	if v := task.Delivery.Product; v != "" {
		d.Product = v
	}
	if v := task.Delivery.Quantity; v != 0 {
		d.Quantity = v
	}
	if v := task.Delivery.DeliveryDate; !v.IsZero() {
		d.DeliveryDate = v
	}

	if err := s.deliveries.Update(ctx, d); err != nil {
		return err
	}

	return s.setStatus(ctx, task, d.Status, models.StatusActive)
}

func (s *Service) freeze(ctx context.Context, task models.DeliveryTask) error {
	return s.changeStatus(ctx, task, models.StatusFrozen)
}

func (s *Service) cancel(ctx context.Context, task models.DeliveryTask) error {
	return errors.New("not implemented")
}

func (s *Service) changeStatus(ctx context.Context, task models.DeliveryTask, to models.DeliveryStatus) error {
	d, err := s.deliveries.Find(ctx, task.Delivery.Number)
	if err != nil {
		return err
	}
	if err := checkTransition(d.Status, to); err != nil {
		return err
	}

	return s.setStatus(ctx, task, d.Status, to)
}

func (s *Service) setStatus(ctx context.Context, task models.DeliveryTask, from, to models.DeliveryStatus) error {
	if err := s.deliveries.SetStatus(ctx, task.Delivery.Number, to); err != nil {
		return err
	}

	return s.record(ctx, task, from, to)
}

func (s *Service) record(ctx context.Context, task models.DeliveryTask, from, to models.DeliveryStatus) error {
	return s.history.Add(ctx, models.HistoryRecord{
		DeliveryNumber: task.Delivery.Number,
		TaskID:         task.TaskID,
		Action:         task.Type,
		Author:         task.Author,
		OldStatus:      from,
		NewStatus:      to,
	})
}
