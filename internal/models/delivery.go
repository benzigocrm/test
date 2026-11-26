package models

import "time"

type DeliveryStatus string

const (
	StatusActive    DeliveryStatus = "active"
	StatusFrozen    DeliveryStatus = "frozen"
	StatusCancelled DeliveryStatus = "cancelled"
)

type Delivery struct {
	Number       string `json:"number"`
	Customer     string `json:"customer"`
	Address      string `json:"address"`
	Product      string `json:"product"`
	Quantity     int    `json:"quantity"`
	DeliveryDate Date
	Status       DeliveryStatus `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// DeliveryCard is a delivery together with its last change.
type DeliveryCard struct {
	Delivery
	LastChange *HistoryRecord `json:"last_change"`
}

type DeliveryFilter struct {
	Status DeliveryStatus
	Limit  int
}

// HistoryRecord is one change of a delivery: what, when, by whom and by which task.
type HistoryRecord struct {
	DeliveryNumber string         `json:"delivery_number"`
	TaskID         string         `json:"task_id"`
	Action         TaskType       `json:"action"`
	Author         string         `json:"author"`
	OldStatus      DeliveryStatus `json:"old_status"`
	NewStatus      DeliveryStatus `json:"new_status"`
	ChangedAt      time.Time      `json:"changed_at"`
}
