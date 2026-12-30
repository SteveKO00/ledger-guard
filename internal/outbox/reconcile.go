package outbox

import (
	"context"
	"errors"
)

func (w *Worker) ReconcileDay(ctx context.Context) error {
	var result string
	if err := w.DB.QueryRowContext(ctx, "SELECT reconcile_tick()").Scan(&result); err != nil {
		return err
	}
	if result == "DISCREPANCY" || result == "RETRY" {
		return errors.New("reconciliation requires attention")
	}
	return nil
}
