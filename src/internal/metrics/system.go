package metrics

import "time"

// Unifies all host's hardware information with the composition of static data
type SystemInfo struct {
	Cpu CpuStaticData
	Mem MemStaticData
	Disk []PartitionStaticData
}

// Presentes the state of consumption for host's hardware resources
type SystemSnapshot struct {
	CpuState CpuDynamicData
	MemState MemDynamicData
	DiskState []PartitionDynamicData
	Timestamp time.Time
}
