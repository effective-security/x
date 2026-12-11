// Package ticker provides a context-aware ticker with callback and status tracking.
//
//	t, err := ticker.Start(ctx, cfg.Interval, "idle", func(ctx context.Context, status string, count int) {
//		refresh(ctx)
//	})
//	if err != nil {
//		return err
//	}
//	defer t.Wait() // for the function that is running
//	defer t.Stop()
package ticker
