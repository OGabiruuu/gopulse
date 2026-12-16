package metrics

import "time"

// Unifies all host's hardware information with the composition of static data
type SystemInfo struct {
	Cpu  CpuStaticData			`json:"cpu"`
	Mem  MemStaticData			`json:"memory"`
	Disk []PartitionStaticData	`json:"disk"`
}

// Presentes the state of consumption for host's hardware resources
type SystemSnapshot struct {
	CpuState  CpuDynamicData			`json:"cpuState"`
	MemState  MemDynamicData			`json:"memState"`
	DiskState []PartitionDynamicData	`json:"diskState"`
	Timestamp time.Time					`json:"timestamp"`
}
