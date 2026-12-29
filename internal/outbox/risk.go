package outbox

import "context"

// ScanRisk processes at most 100 committed sources per invocation.
func (w *Worker) ScanRisk(ctx context.Context) error {
	var scanned int
	return w.DB.QueryRowContext(ctx, "SELECT risk_scan(100)").Scan(&scanned)
}
