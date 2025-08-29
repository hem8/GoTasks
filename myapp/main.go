package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	app := fiber.New()

	app.Get("pingTest", Ping)

	app.Get("/", Root)

	app.Post("/orders", orders.createOrder)

	// go orders-service.createOrder(fiber.)
	go payments.processPayment()
	app.Listen(":" + port)

}

func Ping(c *fiber.Ctx) error {
	return c.SendString("pong")
}

func Root(c *fiber.Ctx) error {
	return c.SendString("Hello OmneNEXT")
}
