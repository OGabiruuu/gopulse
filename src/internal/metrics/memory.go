package metrics

type MemStaticData struct {
	Total uint64	`json:"total"`
}

type MemDynamicData struct {
	Free 	  uint64  `json:"free"`
	Available uint64  `json:"available"`
	Used	  uint64  `json:"used"`
}
