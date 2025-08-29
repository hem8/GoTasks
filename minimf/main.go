package main

import (
	"context"
	"flag"
	"minimf-service/database"
	"minimf-service/handlers"
	"minimf-service/messaging"
	"minimf-service/models"
	"os"
	"strings"

	fiberprometheus "github.com/ansrivas/fiberprometheus/v2"
	"github.com/go-redis/redis/v8"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

var (
	DSN   string
	PORT  string
	debug bool
	SEEDS string
)

// Create a global Redis client
var ctx = context.Background()
var rdb *redis.Client

func initRedis() {
	// redA := os.Getenv("REDIS_CLUSTER_ADDRESSES")
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis address  redA, //
		Password: "",               // no password set
		DB:       0,                // use default DB
	})

	// Test connection
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("Could not connect to Redis: %s", err)
	}
}
func main() {
	initRedis()
	service := "minimf-service"
	flag.BoolVar(&debug, "debug", false, "sets log level to debug")
	flag.Parse()
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	DSN = os.Getenv("DSN")
	if DSN == "" {
		DSN = `host=postgres:5432 user=app password=app123 dbname=ordersdb port=5432 sslmode=disable`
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

	// var wg sync.WaitGroup
	// wg.Add(1)
	// go caching.SimulateNav(ctx, rdb, &wg, []string{"A_SCHEME", "B_SCHEME", "C_SCHEME"})

	// rdb.Set(ctx, "nav:latest"+scheme_code, currentNav).Err()

	msgOrdersCreated := messaging.NewMessaging("orders.placed", strings.Split(SEEDS, ","), rdb)
	go msgOrdersCreated.ProduceRecords()

	go messaging.ConsumerRecords(strings.Split(SEEDS, ","))

	app := fiber.New()

	prom := fiberprometheus.New(service)
	prom.RegisterAt(app, "/metrics") // exposes Prometheus metrics here
	app.Use(prom.Middleware)         // automatic request metrics

	app.Get("/", handlers.Root)
	app.Get("ping", handlers.Ping)
	app.Get("/health", handlers.Health)

	// login_group := app.Group("/api/v1/login")
	// login_group.Post("/", handlers.Login)

	orderHandler := handlers.NewOrdersHandler(database.NewOrderDB(db))
	user_group := app.Group("/api/v1/orders")
	user_group.Post("/", orderHandler.CreateOrder(msgOrdersCreated, rdb, ctx))
	user_group.Get("/:order_id", orderHandler.GetOrdersBy)
	user_group.Get("/all/:limit/:status", orderHandler.GetOrdersByLimit)

	// order_group := app.Group("/api/v1/users/orders")
	// order_group.Post("/", orderHandler.CreateOrder)

	app.Listen(":" + PORT)

	// Wait indefinitely
	// wg.Wait()
}

func Init(db *gorm.DB) {
	db.AutoMigrate(&models.Order{})
}
