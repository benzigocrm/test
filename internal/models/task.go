package models

import "encoding/xml"

// SourceERP marks the tasks of the bakery's own ERP in processed_tasks.
const SourceERP = "erp"

type TaskType string

const (
	TaskCreate TaskType = "CREATE"
	TaskUpdate TaskType = "UPDATE"
	TaskFreeze TaskType = "FREEZE"
	TaskCancel TaskType = "CANCEL"
)

// DeliveryTask is an IN file.
type DeliveryTask struct {
	XMLName  xml.Name     `xml:"delivery_task"`
	TaskID   string       `xml:"task_id"`
	Type     TaskType     `xml:"type"`
	Author   string       `xml:"author"`
	Delivery TaskDelivery `xml:"delivery"`
}

type TaskDelivery struct {
	Number       string `xml:"number"`
	Customer     string `xml:"customer_name"`
	Address      string `xml:"address"`
	Product      string `xml:"product"`
	Quantity     int    `xml:"quantity"`
	DeliveryDate Date   `xml:"delivery_date"`
}

type ResultStatus string

const (
	ResultAccepted  ResultStatus = "ACCEPTED"
	ResultRejected  ResultStatus = "REJECTED"
	ResultDuplicate ResultStatus = "DUPLICATE"
)
