package delivery

import (
	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
)

// Validate checks the task itself, without looking at the stored delivery.
func Validate(task models.DeliveryTask) error {
	d := task.Delivery

	switch {
	case task.TaskID == "":
		return apperr.New(apperr.Invalid, "task_id is required")
	case task.Author == "":
		return apperr.New(apperr.Invalid, "author is required")
	case d.Number == "":
		return apperr.New(apperr.Invalid, "delivery number is required")
	case d.Quantity < 0:
		return apperr.New(apperr.Invalid, "quantity must be positive")
	}

	if task.Type != models.TaskCreate {
		return nil
	}

	switch {
	case d.Customer == "":
		return apperr.New(apperr.Invalid, "customer is required")
	case d.Address == "":
		return apperr.New(apperr.Invalid, "address is required")
	case d.Product == "":
		return apperr.New(apperr.Invalid, "product is required")
	case d.Quantity == 0:
		return apperr.New(apperr.Invalid, "quantity must be positive")
	case d.DeliveryDate.IsZero():
		return apperr.New(apperr.Invalid, "delivery_date is required")
	}

	return nil
}
