package models

import (
	"encoding/json"
	"errors"
	"time"
)

type Order struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	SchemeCode   string    `gorm:"size:100;not null" json:"scheme_code"` // Adjust size as needed
	Side         string    `gorm:"size:10;not null" json:"side"`         // Could be "buy" or "sell", for example
	Amount       float64   `gorm:"not null" json:"amount"`
	Status       string    `gorm:"size:50;not null" json:"status"` // e.g. pending, completed
	NavUsed      float64   `json:"nav_used"`                       // NAV = Net Asset Value
	Units        float64   `json:"units"`                          // Number of units involved in order
	Order_ID     string    `json:"order_id"  gorm:"column:order_id"`
	ContractURL  string    `gorm:"size:255" json:"contract_url"` // URL to contract or document (optional)
	PlacedAt     time.Time `gorm:"not null" json:"placed_at"`
	Confirmed_at time.Time `json:"confirmed_at"`
}

func (o *Order) Validate() error {

	if o.UserID < uint(0) {
		return errors.New("invalid UserID")
	}
	if o.SchemeCode == "" {
		return errors.New("invalid SchemeCode")
	}
	if o.Side == "" {
		return errors.New("invalid Side")
	}
	if o.Units < 0 {
		return errors.New("invalid Units")
	}
	if o.Amount < 0 {
		return errors.New("invalid Amount")
	}
	if o.NavUsed < 0 {
		return errors.New("invalid NavUsed")
	}
	return nil
}

func (o *Order) ToBytes() []byte {
	bytes, _ := json.Marshal(o)
	return bytes
}
