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

// Monitor expects a collector for each of the host's resources,
type Monitor struct {
	cpu Collector[metrics.CpuStaticData, metrics.CpuDynamicData]
	mem Collector[metrics.MemStaticData, metrics.MemDynamicData]
	disk Collector[[]metrics.PartitionStaticData, []metrics.PartitionDynamicData]
}


// Agregates and returns all host's static hardware info
func (m Monitor) GetSystemInfo() (metrics.SystemInfo, error) {
	return metrics.SystemInfo{}, nil
}

// Agregates and generates a snapshot of the host's system consumption in an instant
func (m Monitor) GenerateSnapshot() (metrics.SystemSnapshot, error) {
	return metrics.SystemSnapshot{}, nil
}
