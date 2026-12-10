package main

import (
	"context"
	"log"
	"time"
)

func runAnalyzer(ctx context.Context, repo *GoroutineRepo, interval time.Duration) {
	syncGoroutines(ctx, repo)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			syncGoroutines(ctx, repo)
		}
	}
}

func syncGoroutines(ctx context.Context, repo *GoroutineRepo) {
	opCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	gs := collectGoroutines()
	if err := repo.upsertMany(opCtx, gs); err != nil {
		log.Printf("analyzer: upsert goroutines: %v", err)
	}
}
