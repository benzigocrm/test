package delivery

import (
	"slices"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
)

// An update of a frozen delivery unfreezes it; nothing leaves cancelled.
var transitions = map[models.DeliveryStatus][]models.DeliveryStatus{
	models.StatusActive: {models.StatusActive, models.StatusFrozen, models.StatusCancelled},
	models.StatusFrozen: {models.StatusCancelled},
}

func checkTransition(from, to models.DeliveryStatus) error {
	if slices.Contains(transitions[from], to) {
		return nil
	}

	return apperr.New(apperr.Conflict, "delivery is "+string(from)+" and cannot become "+string(to))
}
