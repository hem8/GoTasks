package models

import (
	"encoding/json"
	"errors"
)

type Orders struct {
	OrderID      string `json:"order_id"  gorm:"primaryKey;"`
	CustomerName string `json:"customer_name"` // Name of the customer
	Address      string `json:"address"`       // Delivery address
	Item         string `json:"item"`          // Item ordered
	Size         string `json:"size"`          // Size of the item
	Status       string `json:"status"`        // Order status: PLACED, PREPARING, etc.
	CreatedAt    int64  `json:"created_at"`    // Timestamp when order was created
	UpdatedAt    int64  `json:"updated_at"`    // Timestamp when order was last updated

	Order_events []OrderEvent `json:"order_events,omitempty" gorm:"foreignKey:Order_ID;references:OrderID"`
}

func (o *Orders) Validate() error {
	if o.CustomerName == "" {
		return errors.New("invalid customerName")
	}
	if o.Address == "" {
		return errors.New("invalid address")
	}
	if o.Item == "" {
		return errors.New("invalid item")
	}
	if o.Size == "" {
		return errors.New("invalid size")
	}
	if o.CustomerName == "" {
		return errors.New("invalid CustomerName")
	}
	return nil
}

func (o *Orders) ToBytes() []byte {
	bytes, _ := json.Marshal(o)
	return bytes
}
