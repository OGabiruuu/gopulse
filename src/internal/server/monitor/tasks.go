package monitor

import (
	"context"
	"sync"
)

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
