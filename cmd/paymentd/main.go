// Payment worker: processes payment intents with retry and DLQ.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"ipd/internal/paymentlaunch"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := paymentlaunch.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
