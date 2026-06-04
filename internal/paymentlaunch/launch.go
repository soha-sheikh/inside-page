package paymentlaunch

import (
	"context"
	"fmt"

	"ipd/internal/paymentapp"
)

func Run(ctx context.Context) error {
	cfg, err := paymentapp.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	app, err := paymentapp.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.Close()
	return app.Run(ctx)
}
