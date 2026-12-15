package collectors

import (
	"context"
	"errors"

	"github.com/OGabiruuu/gopulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/cpu"
)

type CpuCollector struct{}

// Returns the host's main cpu specs
func (c CpuCollector) GetStaticData(ctx context.Context) (metrics.CpuStaticData, error) {
	var data = metrics.CpuStaticData{}

	// Getting the procesors' general info
	cpuInfo, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return metrics.CpuStaticData{}, err
	}
	if len(cpuInfo) == 0 {
		err = errors.New("cpu.InfoWithContext() returned an empty slice")
		return metrics.CpuStaticData{}, err
	}

	// Getting fisical cores number
	cpuCores, err := cpu.Counts(false)
	if err != nil {
		return metrics.CpuStaticData{}, err
	}

	data.VendorId = cpuInfo[0].VendorID
	data.Family = cpuInfo[0].Family
	data.Model = cpuInfo[0].ModelName
	data.CacheSize = cpuInfo[0].CacheSize
	data.Mhz = cpuInfo[0].Mhz
	data.PhysicalCores = int32(cpuCores)

	return data, nil
}

// Returns the current usage times of all host's CPUs agregated
func (c CpuCollector) GetDynamicData(ctx context.Context) (metrics.CpuDynamicData, error) {
	var data = metrics.CpuDynamicData{}

	cpuTimes, err := cpu.TimesWithContext(ctx, false)
	if err != nil {
		return metrics.CpuDynamicData{}, err
	}
	if len(cpuTimes) == 0 {
		err = errors.New("cpu.TimesWithContext returned an empty slice")
		return metrics.CpuDynamicData{}, err
	}

	data.User = cpuTimes[0].User
	data.System = cpuTimes[0].System
	data.Idle = cpuTimes[0].Idle
	data.IoWait = cpuTimes[0].Iowait
	data.Nice = cpuTimes[0].Nice
	data.Steal = cpuTimes[0].Steal
	data.Softirq = cpuTimes[0].Softirq
	data.Irq = cpuTimes[0].Irq

	return data, nil
}
