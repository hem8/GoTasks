package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"minimf-service/models"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog/log"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Messaging struct {
	ChMessaging chan []byte
	Topic       string
	Brokers     []string
	rdb         *redis.Client
	// ConsumerGroup string
}

func NewMessaging(topic string, brokers []string, rdb *redis.Client) *Messaging {
	// var ConsumerGroup string
	// flag.StringVar(&ConsumerGroup, "cg", " ", "--cg=demo-consumer-group")
	// flag.Parse()
	return &Messaging{make(chan []byte), topic, brokers, rdb} //, ConsumerGroup}
}

func (msg *Messaging) ProduceRecords() {
	if msg.Topic == "" {
		panic("invalid topc")
	}

	if len(msg.Brokers) < 1 {
		panic("invalid brokers")
	}

	cl, err := kgo.NewClient(
		kgo.SeedBrokers(msg.Brokers...),
		// kgo.ConsumerGroup(msg.ConsumerGroup),
		// kgo.ConsumeTopics(msg.Topic),
		kgo.RequiredAcks(kgo.AllISRAcks()), // or kgo.RequireOneAck(), kgo.RequireNoAck()
		//kgo.DisableIdempotentWrite()
	)
	if err != nil {
		panic(err)
	}

	defer cl.Close()
	ctx := context.Background()
	for message := range msg.ChMessaging {

		order := new(models.Order)
		json.Unmarshal(message, order)

		// recKey := make([]byte, 8)
		// binary.BigEndian.PutUint64(recKey, uint64(order.OrderID))
		record := &kgo.Record{Topic: msg.Topic, Value: message, Key: []byte(order.Order_ID)} //recKey}

		//
		cl.Produce(ctx, record, func(r *kgo.Record, err error) {
			//defer wg.Done()
			if err != nil {
				fmt.Printf("record had a produce error: %v\n", err)
			}
			//fmt.Println(user)
			fmt.Println("Producer-->", r.ProducerID, "Topid-->", r.Topic, "Partition:", r.Partition, "Offset:", r.Offset, "Value:", order)
		})

		// // Alternatively, ProduceSync exists to synchronously produce a batch of records.
		// if err := cl.ProduceSync(ctx, record).FirstErr(); err != nil {
		// 	fmt.Printf("record had a produce error while synchronously producing: %v\n", err)
		// }
	}
	cl.Flush(ctx)
	log.Print("Closed publishing data")

	// ctx = context.Background()
	// for {
	// 	fetches := cl.PollFetches(ctx)
	// 	if errs := fetches.Errors(); len(errs) > 0 {
	// 		// All errors are retried internally when fetching, but non-retriable errors are
	// 		// returned from polls so that users can notice and take action.
	// 		panic(fmt.Sprint(errs))
	// 	}

	// 	// We can iterate through a record iterator...
	// 	iter := fetches.RecordIter()
	// 	for !iter.Done() {
	// 		record := iter.Next()
	// 		fmt.Println("Partition-->", record.Partition, "Topic-->", record.Topic, string(record.Value), "from an iterator!", record.Key, string(record.Key))
	// 	}

	// 	// // or a callback function.
	// 	// fetches.EachPartition(func(p kgo.FetchTopicPartition) {
	// 	// 	for _, record := range p.Records {
	// 	// 		fmt.Println(string(record.Value), "from range inside a callback!")
	// 	// 	}

	// 	// 	// We can even use a second callback!
	// 	// 	p.EachRecord(func(record *kgo.Record) {
	// 	// 		fmt.Println(string(record.Value), "from a second callback!")
	// 	// 	})
	// 	// })
	// }

}
