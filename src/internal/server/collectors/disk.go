package collectors

import (
	"context"
	"errors"

	"github.com/OGabiruuu/gopulse/internal/metrics"
	"github.com/shirou/gopsutil/v4/disk"
)

type DiskCollector struct{}

// Collect's host's physical mounted partitions
func (c DiskCollector) GetStaticData(ctx context.Context) ([]metrics.PartitionStaticData, error) {
	partitionInfoList, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []metrics.PartitionStaticData{}, err
	}
	if len(partitionInfoList) == 0 {
		return []metrics.PartitionStaticData{}, errors.New("disk.PartitionsWithContext() returned an empty slice")
	}

	data := make([]metrics.PartitionStaticData, len(partitionInfoList))

	for i, partitionInfo := range partitionInfoList {
		data[i].Device = partitionInfo.Device
		data[i].Fstype = partitionInfo.Fstype
		data[i].Mountpoint = partitionInfo.Mountpoint
	}

	return data, nil
}

func (c DiskCollector) GetDynamicData(ctx context.Context) ([]metrics.PartitionDynamicData, error) {
	// Getting the partition list to discover their Mountpoints
	partitionInfoList, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []metrics.PartitionDynamicData{}, err
	}
	if len(partitionInfoList) == 0 {
		return []metrics.PartitionDynamicData{}, errors.New("disk.PartitionsWithContext() returned an empty slice")
	}

	data := make([]metrics.PartitionDynamicData, len(partitionInfoList))

	//Obtaining usage at each partition
	for i, partitionInfo := range partitionInfoList {
		partitionUsage, err := disk.UsageWithContext(ctx, partitionInfo.Mountpoint)
		if err != nil {
			return []metrics.PartitionDynamicData{}, err
		}

		data[i].Mountpoint = partitionInfo.Mountpoint
		data[i].Total = partitionUsage.Total
		data[i].Free = partitionUsage.Free
		data[i].Used = partitionUsage.Used
	}

	return data, nil
}
