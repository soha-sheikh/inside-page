package notifylaunch

import (
	"context"
	"fmt"

	"ipd/internal/notifyapp"
)

// Run starts the notification worker until ctx is cancelled.
func Run(ctx context.Context) error {
	cfg, err := notifyapp.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	app, err := notifyapp.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.Close()
	return app.Run(ctx)
}
