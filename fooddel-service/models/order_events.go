//go:generate mockgen -source=order_event.go -destination=../internal/mocks/mock_order_event.go -package=mocks
package models

import (
	"encoding/json"
	"errors"
)

var (
	ErrInvalidOrderId    = errors.New("invalid order_id field")
	ErrInvalidEvent      = errors.New("invalid event field")
	ErrInvalidTimpeStamp = errors.New("invalid timestamp field")
)

type OrderEvent struct {
	ID        int64           `json:"id"  gorm:"primaryKey;autoIncrement" gorm:"column:id"` // Primary key
	Order_ID  string          `json:"order_id"  gorm:"column:order_id"`                     // Foreign key to orders.order_id
	Event     string          `json:"event"`                                                // Event type (e.g., CREATED, PLACED, etc.)
	Timestamp int64           `json:"timestamp"`                                            // Event timestamp
	Meta      json.RawMessage `json:"meta,omitempty"`                                       // Optional metadata as raw JSON
}

func (oe *OrderEvent) Validate() error {
	if oe.Order_ID == "" {
		return ErrInvalidOrderId
	}
	if oe.Event == "" {
		return ErrInvalidEvent
	}
	if oe.Timestamp < 0 {
		return ErrInvalidTimpeStamp
	}
	return nil
}

type IUser interface {
	Validate() error
	ToString() string
}
