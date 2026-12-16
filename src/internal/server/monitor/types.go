package monitor

import "context"

// A collector abstracts gopsutils returning specif structs for static
// and dynamic data separately
type Collector[S any, D any] interface {
	GetStaticData(ctx context.Context) (S, error)
	GetDynamicData(ctx context.Context) (D, error)
}
