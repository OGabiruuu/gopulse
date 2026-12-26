package metrics

// Contains all the minimal information to indentify the host's CPU
type CpuStaticData struct {
	VendorId  		  string  `json:"vendorId"`
	Family	  		  string  `json:"family"`
	Model 	  		  string  `json:"model"`
	PhysicalCores	  int32   `json:"physicalCores"`
	CacheSize 		  int32	  `json:"cacheSize"`
	Mhz		  		  float64  `json:"mhz"`
}

type CpuDynamicData struct {
	User    float64  `json:"user"`
	System  float64  `json:"system"`
	Idle    float64  `json:"idle"`
	IoWait  float64  `json:"ioWait"`
	Nice    float64  `json:"nice"`
	Steal   float64  `json:"Steal"`
	Softirq float64  `json:"Softirq"`
	Irq     float64  `json:"Irq"`
}
