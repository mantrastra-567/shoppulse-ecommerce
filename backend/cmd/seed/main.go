package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/shoppulse-ecommerce/config"
	"github.com/mantrastra-567/shoppulse-ecommerce/seed"
)

func main() {
	reset := flag.Bool("reset", false, "Drop and re-seed the competition dataset")
	flag.Parse()

	config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Fatalf("[SETUP ERROR] %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := seed.SeedAll(ctx, config.MongoDB, *reset); err != nil {
		log.Fatalf("[SEED ERROR] %v", err)
	}
	fmt.Printf("Seed completed (reset = %t)\n", *reset)
}