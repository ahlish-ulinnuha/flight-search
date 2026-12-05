package main

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

const (
	providerTimeout = time.Second
	maxAttempts     = 3
)

func fetchAll(ctx context.Context, list []Provider) (flights []Flight, failed []string) {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	for _, p := range list {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := fetchWithRetry(ctx, p)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				log.Printf("%s failed: %v", p.Name, err)
				failed = append(failed, p.Name)
				return
			}
			for _, f := range result {
				f.complete()
				if err := f.validate(); err != nil {
					log.Printf("skip flight %s: %v", f.ID, err)
					continue
				}
				flights = append(flights, f)
			}
		}()
	}
	wg.Wait()
	log.Printf("fetchAll: %d flights, failed providers: %v", len(flights), failed)
	return flights, failed
}

func fetchWithRetry(ctx context.Context, p Provider) ([]Flight, error) {
	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()

	backoff := 50 * time.Millisecond
	for attempt := 1; ; attempt++ {
		flights, err := p.Fetch(ctx)
		if err == nil || !errors.Is(err, errProviderUnavailable) || attempt == maxAttempts {
			return flights, err
		}
		select {
		case <-time.After(backoff):
			backoff *= 2
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
