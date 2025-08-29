package main

import (
	"flag"
	"fooddel-service/database"
	"fooddel-service/handlers"
	"fooddel-service/messaging"
	"fooddel-service/models"
	"os"
	"strings"

	fiberprometheus "github.com/ansrivas/fiberprometheus/v2"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

var (
	DSN   string
	PORT  string
	debug bool
	//Seeds []string = []string{"kafka1:9092", "kafka2:9092", "kafka3:9092"}
	//SeedsD    []string = []string{"localhost:19092", "localhost:29092", "localhost:39092"}
	//KAFKASEED []string
	SEEDS string
)

// type Config struct {
// 	DSN   string
// 	PORT  string
// 	SEEDS string
// }

func main() {

	// _ = godotenv.Load(".env.example")

	// var cfg Config
	// if err := env.Parse(&cfg); err != nil {
	// 	log.Fatal(err)
	// }

	service := "fooddel-service"
	flag.BoolVar(&debug, "debug", false, "sets log level to debug")
	flag.Parse()
	// Default level for this example is info, unless debug flag is present
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	DSN = os.Getenv("DSN")
	if DSN == "" {
		DSN = `host=localhost user=app password=app123 dbname=ordersdb port=5432 sslmode=disable`
		log.Info().Msg(DSN)
	}
	PORT = os.Getenv("PORT")
	if PORT == "" {
		PORT = "8080"
	}

	SEEDS = os.Getenv("KAFKA_BROKERS")
	if SEEDS == "" {
		SEEDS = "localhost:19092, localhost:29092, localhost:39092"
	}

	db, err := database.GetConnection(DSN)

	if err != nil {
		//log.Fatal().Msg("unable to connect to the database..." + err.Error())
		log.Fatal().
			Err(err).
			Str("service", service).
			Msgf("unable to connect to the database %s", service)
	}
	log.Info().Str("service", service).Msg("database connection is established")
	Init(db)

	msgOrdersCreated := messaging.NewMessaging("orders.v1", strings.Split(SEEDS, ","))
	go msgOrdersCreated.ProduceRecords()

	go messaging.ConsumerRecords(strings.Split(SEEDS, ","))

	app := fiber.New()

	prom := fiberprometheus.New(service)
	prom.RegisterAt(app, "/metrics") // exposes Prometheus metrics here
	app.Use(prom.Middleware)         // automatic request metrics

	app.Get("/", handlers.Root)
	app.Get("ping", handlers.Ping)
	app.Get("/health", handlers.Health)

	orderHandler := handlers.NewOrdersHandler(database.NewOrdersDB(db))
	user_group := app.Group("/api/v1/orders")
	user_group.Post("/", orderHandler.CreateOrder(msgOrdersCreated))
	user_group.Get("/:order_id", orderHandler.GetOrdersBy)
	user_group.Get("/all/:limit/:status", orderHandler.GetOrdersByLimit)

	// order_group := app.Group("/api/v1/users/orders")
	// order_group.Post("/", orderHandler.CreateOrder)

	app.Listen(":" + PORT)

}

func Init(db *gorm.DB) {
	db.AutoMigrate(&models.Orders{}, &models.OrderEvent{})
}
