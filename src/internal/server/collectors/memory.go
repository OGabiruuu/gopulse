package collectors

import (
	"context"

	"github.com/OGabiruuu/gopulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/mem"
)

type MemCollector struct{}

// Returns the host's total ammount of virtual memory
func (c MemCollector) GetStaticData(ctx context.Context) (metrics.MemStaticData, error) {
	var data = metrics.MemStaticData{}

	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return metrics.MemStaticData{}, err
	}

	data.Total = v.Total
	return data, nil
}

func (c MemCollector) GetDynamicData(ctx context.Context) (metrics.MemDynamicData, error) {
	var data = metrics.MemDynamicData{}

	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return metrics.MemDynamicData{}, err
	}

	data.Available = v.Available
	data.Free = v.Free
	data.Used = v.Used

	return data, nil
}
