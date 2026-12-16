package monitor

import (
	"context"
	"sync"
	"time"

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

// Auxiliar function to implement a CollectionTaks as a go routine, propagating errors with fan-in/fan-out
func parallelCollectionTask(wg *sync.WaitGroup, errCh chan<- error, collectionTask func() error) {
	defer wg.Done()

	err := collectionTask()
	if err != nil {
		errCh <- err
	}
}

// Constructs a monitor with the passed collectors for each resource
func NewMonitor(
	cpu Collector[metrics.CpuStaticData, metrics.CpuDynamicData],
	mem Collector[metrics.MemStaticData, metrics.MemDynamicData],
	disk Collector[[]metrics.PartitionStaticData, []metrics.PartitionDynamicData],
) *Monitor {
	return &Monitor {
		cpu: cpu,
		mem: mem,
		disk: disk,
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
			return metrics.SystemInfo{}, err
		}
	}

	return system, nil
}

// Agregates and generates a snapshot of the host's system consumption in an instant
func (m *Monitor) GenerateSnapshot(ctx context.Context) (metrics.SystemSnapshot, error) {
	snapshot := metrics.SystemSnapshot{}

	// Creating all the dynamic collect tasks
	tasks := []func() error {
		collectionTask(ctx, &snapshot.CpuState, m.cpu.GetDynamicData),
		collectionTask(ctx, &snapshot.MemState, m.mem.GetDynamicData),
		collectionTask(ctx, &snapshot.DiskState, m.disk.GetDynamicData),
	}

	// Executing concurrently with fan-out/fan-in
	errCh := make(chan error, len(tasks))
	wg := sync.WaitGroup{}

	for _, task := range tasks {
		wg.Add(1)
		go parallelCollectionTask(&wg, errCh, task)
	}
	wg.Wait()
	close(errCh)

	// Fan-in to verify any error
	for err := range errCh {
		return metrics.SystemSnapshot{}, err
	}

	// Adding the timestamp
	snapshot.Timestamp = time.Now().UTC()
	return snapshot, nil
}
