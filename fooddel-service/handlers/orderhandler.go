//go:generate mockgen -source=orderhandler.go -destination=../internal/mocks/mock_orderhandler.go -package=mocks
package handlers

import (
	"errors"
	"fooddel-service/database"
	"fooddel-service/messaging"
	"fooddel-service/models"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type OrdersHandler struct {
	database.IOrdersDB // prmoted field
}

type IOrdersHandler interface {
	CreateOrder(msg *messaging.Messaging) func(c *fiber.Ctx) error
	GetOrdersBy(c *fiber.Ctx) error
	GetOrdersByLimit(c *fiber.Ctx) error
	GenerateOrderEvents(order *models.Orders, msg *messaging.Messaging) error
}

func NewOrdersHandler(iorderdb database.IOrdersDB) IOrdersHandler {
	return &OrdersHandler{iorderdb}
}

func (oh *OrdersHandler) CreateOrder(msg *messaging.Messaging) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		order := new(models.Orders)
		err := c.BodyParser(order)
		if err != nil {
			return err
		}

		err = order.Validate()
		if err != nil {
			return err
		}
		order.OrderID = "ORD-" + strconv.Itoa(rand.IntN(10000))
		order.Status = "PLACED"
		order.CreatedAt = time.Now().Unix()
		order.Order_events = []models.OrderEvent{
			{
				Order_ID:  order.OrderID,
				Event:     "PLACED",
				Timestamp: time.Now().Unix(),
			},
		}

		order, err = oh.Create(order)
		if err != nil {
			return err
		}

		oh.GenerateOrderEvents(order, msg)

		msg.ChMessaging <- order.ToBytes()
		return c.JSON(order)
	}
}

func (uh *OrdersHandler) GetOrdersBy(c *fiber.Ctx) error {
	id := c.Params("order_id") // Retrieves the value of ":id"

	// _id := strings.TrimSpace(id)

	order, err := uh.GetBy(id)
	if err != nil {
		log.Err(err).Msg("data might not be available or some sql issue")
		return errors.New("something went wrong or no data available with that id")
	}

	return c.JSON(order)
}

func (oh *OrdersHandler) GetOrdersByLimit(c *fiber.Ctx) error {
	limit := c.Params("limit") // Retrieves the value of ":id"

	l, err := strconv.Atoi(limit)
	if err != nil {
		return errors.New("invalid limit")
	}

	status := c.Params("status") // Retrieves the value of ":status"

	orders, err := oh.GetByLimit(l, status)
	if err != nil {
		log.Err(err).Msg("data might not be available or some sql issue")
		return errors.New("something went wrong or no data available with that id")
	}

	return c.JSON(orders)
}

func (oh *OrdersHandler) GenerateOrderEvents(order *models.Orders, msg *messaging.Messaging) error {
	go func(order *models.Orders) {
		statuses := []string{"PREPARING", "COOKING", "OUT_FOR_DELIVERY", "DELIVERED"}
		for _, status := range statuses {
			time.Sleep(time.Duration(rand.IntN(3)+1) * time.Second)
			updatetime := time.Now().Unix()
			event := models.OrderEvent{
				Order_ID:  order.OrderID,
				Event:     status,
				Timestamp: updatetime,
			}
			updatedOrder := &models.Orders{Status: status,
				OrderID:      order.OrderID,
				UpdatedAt:    updatetime,
				Order_events: []models.OrderEvent{event},
			}
			_, err := oh.IOrdersDB.UpdateOrderDb(order, updatedOrder)

			if err != nil {
				log.Error().Err(err).Msg("failed to update order status")
				continue
			}

			_, err = oh.IOrdersDB.CreateEvent(&event)
			if err != nil {
				log.Error().Err(err).Msg("failed to update event status")
				continue
			}

			msg.ChMessaging <- order.ToBytes()
		}
	}(order)
	return nil
}
