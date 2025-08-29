package handlers

import (
	"fmt"
	"log"
	"time"
	"trade-service/models"

	"trade-service/database"

	"github.com/gofiber/fiber/v2"
)

type TradeHandler struct {
	database.ITradeDB // prmoted field
}

type ITradeHandler interface {
	AddTrade() func(c *fiber.Ctx) error
	GetNetPosition() (map[string]struct {
		Shares     int
		Investment float64
	}, error)
}

func NewTradeHandler(ITradeDB database.ITradeDB) ITradeHandler {
	return &TradeHandler{ITradeDB}
}

func (th *TradeHandler) AddTrade() func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		trade := new(models.Trade)
		err := c.BodyParser(trade)
		if err != nil {
			return err
		}

		err = trade.Validate()
		if err != nil {
			return err
		}

		trade.Status = "active"
		trade.LastModified = time.Now().Unix()

		trade, err = th.Create(trade)
		if err != nil {
			return err
		}

		positions, err := th.GetNetPosition()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("POS size ", len(positions))
		for symbol, p := range positions {
			fmt.Printf("%s: %d shares, Net Investment: ₹%.2f\n", symbol, p.Shares, p.Investment)
		}

		return c.JSON(trade)
	}
}

func (th *TradeHandler) GetNetPosition() (map[string]struct {
	Shares     int
	Investment float64
}, error) {
	var trades []models.Trade
	trades, err := th.GetByLimit(10, -1)
	if err != nil {
		return nil, err
	}
	positions := make(map[string]struct {
		Shares     int
		Investment float64
	})

	for _, t := range trades {
		pos := positions[t.Symbol]
		switch t.TransType {
		case "B":
			pos.Shares += int(t.Quantity)
			pos.Investment += float64(t.Quantity) * float64(t.Price)
		case "S":
			if pos.Shares == 0 {
				fmt.Println("Error: Selling without buying")
				return nil, err
			}
			pos.Investment = float64(pos.Shares-int(t.Quantity)) * (pos.Investment / float64(pos.Shares))
			pos.Shares -= int(t.Quantity)
		}

		positions[t.Symbol] = pos
	}

	return positions, nil
}
