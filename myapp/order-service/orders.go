package orders

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Order struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

var (
	Topic         string
	ConsumerGroup string
	SEEDS         string
)

type Messaging struct {
	ChMessaging chan []byte
	Topic       string
	Brokers     []string
}

// func main() {

// 	app := fiber.New()
// 	app.Post("/orders", createOrder)

// 	go consumePaymentEvents()

// 	log.Fatal(app.Listen(":8089"))
// }

type OrderCreatedEvent struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

func createOrder(c *fiber.Ctx) error {
	var newOrder Order
	if err := c.BodyParser(&newOrder); err != nil {
		return c.JSON(http.StatusBadRequest)
	}
	SEEDS = os.Getenv("KAFKA_BROKERS")
	if SEEDS == "" {
		SEEDS = "localhost:19092, localhost:29092, localhost:39092"
	}
	newOrder.Status = "Pending"
	ordevent, err := json.Marshal(newOrder)
	if err != nil {
		return c.JSON("Failed to marshal event")
	}
	ordtopic := "orders"
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(strings.Split(SEEDS, ",")...),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		panic(err)
	}
	defer cl.Close()
	ctx := context.Background()
	record := &kgo.Record{Topic: ordtopic, Value: ordevent, Key: nil}
	cl.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			fmt.Printf("record had a produce error: %v\n", err)
		}
		fmt.Println("Producer-->", r.ProducerID, "Topid-->", r.Topic, "Partition:", r.Partition, "Offset:", r.Offset, "Value:", newOrder)
	})
	cl.Flush(ctx)
	log.Print("Closed publishing data")
	return c.JSON(newOrder)
}

func consumePaymentEvents() {
	flag.StringVar(&Topic, "topic", "payments.v1", "--topic=payments.v1")
	flag.StringVar(&ConsumerGroup, "cg", "payments-consumer-group", "--cg=payments-consumer-group")
	flag.Parse()

	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(strings.Split(SEEDS, ",")...),
		kgo.ConsumerGroup(ConsumerGroup),
		kgo.ConsumeTopics(Topic),
	)
	if err != nil {
		log.Printf("Failed to create consumer: %v", err)
		return
	}
	defer consumer.Close()

	for {
		ctx := context.Background()
		time.Sleep(time.Second * 5)
		for {
			fetches := consumer.PollFetches(ctx)
			if errs := fetches.Errors(); len(errs) > 0 {
				panic(fmt.Sprint(errs))
			}
			iter := fetches.RecordIter()
			for !iter.Done() {
				record := iter.Next()
				var orderEvent OrderCreatedEvent
				if err := json.Unmarshal(record.Value, &orderEvent); err != nil {
					log.Printf("Failed to unmarshal event: %v", err)
					continue
				}
				fmt.Println("Partition-->", record.Partition, "Topic-->", record.Topic, orderEvent, "from an iterator!")
			}
		}
	}
}
