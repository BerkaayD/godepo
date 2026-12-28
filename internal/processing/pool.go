package processing

import (
	"context"
	"sync"

	"godepo/internal/model"
)

// Run, sonuç kanalı kapanana kadar okunmak üzere her başlatılan işe bir sonuç üretir.
func (p Processor) Run(ctx context.Context, orders []model.Order, workers, queueSize int) <-chan model.Result {
	jobs := make(chan model.Order, min(queueSize, max(1, len(orders))))
	results := make(chan model.Result)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, order := range orders {
			select {
			case <-ctx.Done():
				return
			case jobs <- order:
			}
		}
	}()

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for order := range jobs {
				// Tamponda kalmış fakat henüz başlamamış işleri kesintide bırak.
				if ctx.Err() != nil {
					return
				}
				results <- p.process(order)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
