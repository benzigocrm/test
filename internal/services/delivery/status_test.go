package delivery

import (
	"testing"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
)

func TestCheckTransition(t *testing.T) {
	tests := []struct {
		from, to models.DeliveryStatus
		allowed  bool
	}{
		{models.StatusActive, models.StatusActive, true},
		{models.StatusActive, models.StatusFrozen, true},
		{models.StatusActive, models.StatusCancelled, true},
		{models.StatusFrozen, models.StatusActive, true},
		{models.StatusFrozen, models.StatusFrozen, false},
		{models.StatusFrozen, models.StatusCancelled, true},
		{models.StatusCancelled, models.StatusActive, false},
		{models.StatusCancelled, models.StatusFrozen, false},
		{models.StatusCancelled, models.StatusCancelled, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+" to "+string(tt.to), func(t *testing.T) {
			err := checkTransition(tt.from, tt.to)
			if tt.allowed && err != nil {
				t.Fatalf("expected the transition to be allowed, got %v", err)
			}
			if !tt.allowed {
				if e := apperr.As(err); e == nil || e.Kind != apperr.Conflict {
					t.Fatalf("expected a conflict, got %v", err)
				}
			}
		})
	}
}
