//go:generate mockgen -source=ordersdb.go -destination=../internal/mocks/mock_ordersdb.go -package=mocks

package database

import (
	"fooddel-service/models"

	"gorm.io/gorm"
)

type IOrdersDB interface {
	Create(order *models.Orders) (*models.Orders, error)
	CreateEvent(OrdersEvnt *models.OrderEvent) (*models.OrderEvent, error)
	GetBy(order_id string) (*models.Orders, error)
	GetByLimit(limit int, status string) ([]models.Orders, error)
	// CreateOrderEvent(orderEvnt *models.OrderEvent) (*models.OrderEvent, error)
	UpdateOrderDb(exitingO *models.Orders, updatedO *models.Orders) (*models.Orders, error)
}

type OrdersDb struct {
	DB *gorm.DB
}

func NewOrdersDB(db *gorm.DB) IOrdersDB {
	return &OrdersDb{db}
}

func (udb *OrdersDb) Create(Orders *models.Orders) (*models.Orders, error) {
	tx := udb.DB.Create(Orders)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return Orders, nil
}
func (udb *OrdersDb) CreateEvent(OrdersEvnt *models.OrderEvent) (*models.OrderEvent, error) {
	tx := udb.DB.Create(OrdersEvnt)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return OrdersEvnt, nil
}

func (udb *OrdersDb) GetBy(order_id string) (*models.Orders, error) {
	order := new(models.Orders)
	// tx := udb.DB.Preload("Order_events").First(Orders, order_id)
	tx := udb.DB.Preload("Order_events").Model(order).Where("order_id = ?", order_id).Find(order)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return order, nil
}

func (udb *OrdersDb) GetByLimit(limit int, status string) ([]models.Orders, error) {
	var orders []models.Orders

	tx := udb.DB.Preload("Order_events").Limit(limit).Where("status = ?", status).
		Find(&orders)

	if tx.Error != nil {
		return nil, tx.Error
	}

	return orders, nil
}

func (udb *OrdersDb) UpdateOrderDb(exitingO *models.Orders, updatedO *models.Orders) (*models.Orders, error) {
	// if err := udb.DB.AutoMigrate(&models.Order{}); err != nil {
	// 	return nil, err
	// }
	tx := udb.DB.Model(exitingO).Where("order_id = ?", exitingO.OrderID).Updates(updatedO)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return updatedO, nil
}

// func (udb *OrdersDb) CreateOrderEvent(orderEvnt *models.OrderEvent) (*models.OrderEvent, error) {
// 	_, err := udb.GetBy(uint(orderEvnt.ID))
// 	if err != nil {
// 		return nil, errors.New("invalid user or user not found")
// 	}

// 	tx := udb.DB.Create(orderEvnt)
// 	if tx.Error != nil {
// 		return nil, tx.Error
// 	}
// 	return orderEvnt, nil
// }
