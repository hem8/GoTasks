package models

import (
	"encoding/json"
	"errors"
)

type Trade struct {
	CommonModel
	Symbol    string  `json:"symbol"`
	TransType string  `json:"trans_type"`
	Quantity  uint    `json:"quantity"`
	Price     float32 `json:"price"`
}

func (u *Trade) Validate() error {
	if u.Symbol == "" {
		return errors.New("invalid symbol")
	}
	if u.TransType != "B" && u.TransType != "S" {
		return errors.New("invalid transtype")
	}
	if u.Quantity == 0 {
		return errors.New("invalid quantity")
	}
	if u.Price == 0 {
		return errors.New("invalid price")
	}
	return nil
}

func (t *Trade) ToBytes() ([]byte, error) {
	return json.Marshal(t)
}
