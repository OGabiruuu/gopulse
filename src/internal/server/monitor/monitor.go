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

// Auxiliar function to generycally call any of Collector interface's implementers
func collectionTask[T any](ctx context.Context, resourceDest *T, collect func(context.Context) (T, error)) func() (error) {
	return func() error {
		resourceData, err := collect(ctx)
		if err != nil {
			return err
		}

		*resourceDest = resourceData
		return nil
	}
}

// Agregates and returns all host's static hardware info
func (m *Monitor) GetSystemInfo(ctx context.Context) (metrics.SystemInfo, error) {
	system := metrics.SystemInfo{}

	// Creating an array of our collection tasks
	tasks := []func() error {
		collectionTask(ctx, &system.Cpu, m.cpu.GetStaticData),
		collectionTask(ctx, &system.Mem, m.mem.GetStaticData),
		collectionTask(ctx, &system.Disk, m.disk.GetStaticData),
	}

	// Disparating all collect calls and verifying errors
	for _, task := range tasks {
		err := task()
		if err != nil {
			return metrics.SystemInfo{}, nil
		}
	}

	return system, nil
}

// Agregates and generates a snapshot of the host's system consumption in an instant
func (m *Monitor) GenerateSnapshot() (metrics.SystemSnapshot, error) {
	return metrics.SystemSnapshot{}, nil
}
