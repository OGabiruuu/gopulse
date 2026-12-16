package monitor

import (
	"context"
	"github.com/OGabiruuu/gopulse/internal/metrics"
)

// A collector abstracts gopsutils returning specif structs for static
// and dynamic data separately
type Collector[S any, D any] interface {
	GetStaticData(ctx context.Context) (S, error)
	GetDynamicData(ctx context.Context) (D, error)
}


// Auxiliar struct for returning data with errors in run() channels
type SnapshotResult struct {
	Count	 uint64
	Snapshot metrics.SystemSnapshot
	error	 error
}
