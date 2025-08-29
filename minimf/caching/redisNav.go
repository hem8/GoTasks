package caching

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

func GenerateNAV(scheme_code string, rdb *redis.Client, ctx context.Context) {
	min := 1000.0
	max := 10000.0
	rdb.Set(ctx, "nav:latest:"+scheme_code, rand.Float64()*(max-min), 0).Err()
}

// simulateNav constantly generates and publishes simulated NAV prices.
func SimulateNav(ctx context.Context, client *redis.Client, wg *sync.WaitGroup, scheme_codes []string) {
	defer wg.Done()

	// Use a time.Ticker to fire an event every minute.
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	// Initial NAV price
	currentNav := 100.0

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Shutting down NAV simulator.")
			return
		case <-ticker.C:
			// Simulate a slight fluctuation in the NAV price
			fluctuation := rand.Float64()*2 - 1 // Random number between -1.0 and 1.0
			currentNav += fluctuation

			// Publish the new NAV price to Redis
			//for each scheme_code in list of scheme_codes do publish below
			for _, scheme_code := range scheme_codes {
				fmt.Println("publishing NAV %v : %v", currentNav, scheme_code)
				client.Set(ctx, "nav:latest"+scheme_code, currentNav, 0).Err()
			}
		}
	}
}
