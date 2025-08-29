//go:generate mockgen -source=Orderdb.go -destination=../internal/mocks/mock_Orderdb.go -package=mocks

package database

import (
	"minimf-service/models"

	"gorm.io/gorm"
)

type IOrdersDB interface {
	Create(order *models.Order) (*models.Order, error)
	GetBy(order_id string) (*models.Order, error)
	GetByLimit(limit int, status string) ([]models.Order, error)
	UpdateOrderDb(exitingO *models.Order, updatedO *models.Order) (*models.Order, error)
}

type OrderDb struct {
	DB *gorm.DB
}

func NewOrderDB(db *gorm.DB) IOrdersDB {
	return &OrderDb{db}
}

func (udb *OrderDb) Create(Order *models.Order) (*models.Order, error) {
	tx := udb.DB.Create(Order)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return Order, nil
}

func (udb *OrderDb) GetBy(order_id string) (*models.Order, error) {
	order := new(models.Order)
	tx := udb.DB.First(order, order_id)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return order, nil
}

func (udb *OrderDb) GetByLimit(limit int, status string) ([]models.Order, error) {
	var Order []models.Order
	//Preload("Order_events").
	tx := udb.DB.Limit(limit).Where("status = ?", status).
		Find(&Order)

	if tx.Error != nil {
		return nil, tx.Error
	}

	return Order, nil
}

func (udb *OrderDb) UpdateOrderDb(exitingO *models.Order, updatedO *models.Order) (*models.Order, error) {
	// if err := udb.DB.AutoMigrate(&models.Order{}); err != nil {
	// 	return nil, err
	// }
	tx := udb.DB.Model(exitingO).Where("order_id = ?", exitingO.Order_ID).Updates(updatedO)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return updatedO, nil
}
