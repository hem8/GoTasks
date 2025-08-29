//go:generate mockgen -source=orderhandler.go -destination=../internal/mocks/mock_orderhandler.go -package=mocks
package handlers

import (
	"context"
	"errors"
	"math/rand/v2"
	"minimf-service/database"
	"minimf-service/messaging"
	"minimf-service/models"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type OrdersHandler struct {
	database.IOrdersDB // prmoted field
}

type IOrdersHandler interface {
	CreateOrder(msg *messaging.Messaging, rdb *redis.Client, ctx context.Context) func(c *fiber.Ctx) error
	GetOrdersBy(c *fiber.Ctx) error
	GetOrdersByLimit(c *fiber.Ctx) error
}

func NewOrdersHandler(iorderdb database.IOrdersDB) IOrdersHandler {
	return &OrdersHandler{iorderdb}
}

func (oh *OrdersHandler) CreateOrder(msg *messaging.Messaging, rdb *redis.Client, ctx context.Context) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		order := new(models.Order)
		err := c.BodyParser(order)
		if err != nil {
			return err
		}

		err = order.Validate()
		if err != nil {
			return err
		}
		order.Order_ID = "ORD-" + strconv.Itoa(rand.IntN(10000))
		order.Status = "PLACED"
		order.PlacedAt = time.Now()
		// order.NavUsed, err = strconv.ParseFloat(rdb.Get(ctx, "nav:latest:"+order.SchemeCode).Val(), 64)
		if err != nil {
			return err
		}
		order, err = oh.Create(order)
		if err != nil {
			return err
		}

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
