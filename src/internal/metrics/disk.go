package metrics

type PartitionStaticData struct {
	Device	   string  `json:"device"`
	Mountpoint string  `json:"mountpoint"`
	Fstype	   string  `json:"fstype"`
}

type PartitionDynamicData struct {
	Mountpoint string `json:"mountpoint"`
	Total 	   uint64  `json:"total"`
	Used  	   uint64  `json:"used"`
	Free  	   uint64  `json:"free"`
}
