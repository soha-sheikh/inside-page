// Notifier worker: delivers queued notifications with retry and DLQ.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"ipd/internal/notifylaunch"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := notifylaunch.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
