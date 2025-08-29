package database

import (
	"trade-service/models"

	"gorm.io/gorm"
)

type ITradeDB interface {
	Create(user *models.Trade) (*models.Trade, error)
	AddTrade(user *models.Trade) (*models.Trade, error)
	GetBy(id uint) (*models.Trade, error)
	GetByLimit(limit, offset int) ([]models.Trade, error)
}
type TradeDb struct {
	DB *gorm.DB
}

func NewITradeDB(db *gorm.DB) ITradeDB {
	return &TradeDb{db}
}

func (udb *TradeDb) Create(trade *models.Trade) (*models.Trade, error) {
	tx := udb.DB.Create(trade)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return trade, nil
}

func (udb *TradeDb) AddTrade(trade *models.Trade) (*models.Trade, error) {
	tx := udb.DB.Create(trade)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return trade, nil
}

func (udb *TradeDb) GetBy(id uint) (*models.Trade, error) {
	trade := new(models.Trade)
	tx := udb.DB.Preload("Trades").First(trade, id)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return trade, nil
}

func (udb *TradeDb) GetByLimit(limit, offset int) ([]models.Trade, error) {
	var trades []models.Trade
	tx := udb.DB.Limit(limit).Offset(offset).Find(&trades)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return trades, nil
}
