package payments

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type OrderCreatedEvent struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}

type PaymentEvent struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

var (
	Topic         string
	ConsumerGroup string
	SEEDS         string
)

func processPayment() {
	flag.StringVar(&Topic, "topic", "orders.v1", "--topic=orders.v1")
	flag.StringVar(&ConsumerGroup, "cg", "orders-consumer-group", "--cg=orders-consumer-group")
	flag.Parse()

	SEEDS = os.Getenv("KAFKA_BROKERS")
	if SEEDS == "" {
		SEEDS = "localhost:19092, localhost:29092, localhost:39092"
	}
	clcons, err := kgo.NewClient(
		kgo.SeedBrokers(strings.Split(SEEDS, ",")...),
		kgo.ConsumerGroup(ConsumerGroup),
		kgo.ConsumeTopics(Topic),
	)
	if err != nil {
		log.Printf("Failed to create consumer: %v", err)
		return
	}
	defer clcons.Close()

	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	log.Println("Payment service is running and listening for order events...")

	var orderEvent OrderCreatedEvent
	for {
		ctx := context.Background()
		time.Sleep(time.Second * 5)
		for {
			fetches := clcons.PollFetches(ctx)
			if errs := fetches.Errors(); len(errs) > 0 {
				panic(fmt.Sprint(errs))
			}
			iter := fetches.RecordIter()
			for !iter.Done() {
				record := iter.Next()
				if err := json.Unmarshal(record.Value, &orderEvent); err != nil {
					log.Printf("Failed to unmarshal event: %v", err)
					continue
				}
				fmt.Println("Partition-->", record.Partition, "Topic-->", record.Topic, orderEvent, "from an iterator!")
			}
		}

		// Simulate payment processing
		log.Printf("Processing payment for order: %s, amount: %f", orderEvent.ID, orderEvent.Amount)
		time.Sleep(2 * time.Second) // Simulate work

		var paymentEvent PaymentEvent
		paymentEvent.ID = orderEvent.ID

		// Simulate success or failure
		if orderEvent.Amount > 100 { // Example failure condition
			paymentEvent.Status = "Failed"
		} else {
			paymentEvent.Status = "Processed"
		}
		SEEDS = os.Getenv("KAFKA_BROKERS")
		if SEEDS == "" {
			SEEDS = "localhost:19092, localhost:29092, localhost:39092"
		}
		eventBytes, _ := json.Marshal(paymentEvent)
		cl, err := kgo.NewClient(
			kgo.SeedBrokers(strings.Split(SEEDS, ",")...),
			kgo.RequiredAcks(kgo.AllISRAcks()),
		)
		if err != nil {
			panic(err)
		}

		defer cl.Close()
		ctx = context.Background()

		record := &kgo.Record{Topic: "payments.v1", Value: eventBytes, Key: nil}
		cl.Produce(ctx, record, func(r *kgo.Record, err error) {
			if err != nil {
				fmt.Printf("record had a produce error: %v\n", err)
			}
			fmt.Println("Producer-->", r.ProducerID, "Topid-->", r.Topic, "Partition:", r.Partition, "Offset:", r.Offset, "Value:", paymentEvent)
		})

		cl.Flush(ctx)
		log.Print("Closed publishing data")

		log.Printf("Published payment event for order %s: status %s", paymentEvent.ID, paymentEvent.Status)
	}
}
