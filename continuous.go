package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// RunWatsonContinuousAnalysis runs continuous pod health analysis using Watson
func RunWatsonContinuousAnalysis(ctx context.Context, watson *Watson) error {
	interval, err := time.ParseDuration(watson.config.Analysis.Interval)
	if err != nil {
		return fmt.Errorf("Watson invalid analysis interval: %w", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Watson: Starting continuous analysis with interval: %s", interval)

	for {
		select {
		case <-ctx.Done():
			log.Println("Watson: Stopping continuous analysis")
			return ctx.Err()
		case <-ticker.C:
			log.Println("Watson: Running scheduled pod health analysis...")
			analyses, err := watson.AnalyzeAllPods(ctx)
			if err != nil {
				log.Printf("Watson error during analysis: %v", err)
				continue
			}

			if err := OutputWatsonAnalysis(analyses, watson.config.Analysis.OutputFormat); err != nil {
				log.Printf("Watson error outputting analysis: %v", err)
			}
		}
	}
}