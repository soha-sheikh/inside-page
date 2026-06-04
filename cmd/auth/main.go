// Auth service: identity registration/login with isolated auth database, optional Redis rate limits, optional Kafka events.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"ipd/internal/authlaunch"
)

func main() {
	authlaunch.SetGinRelease()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := authlaunch.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
