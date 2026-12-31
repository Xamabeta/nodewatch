package agent

import (
	"fmt"
	"log"
	"nodewatch/internal/collector"
	"nodewatch/internal/display"
	"time"
)

type Config struct {
	Interval time.Duration
	JSON     bool
	Count    int
}

func Run(config Config) error {

	if config.Interval < 0 {
		return fmt.Errorf("interval cannot be negative: %s", config.Interval)
	}

	if config.Count < 0 {
		return fmt.Errorf("count cannot be negative: %d", config.Count)
	}

	if config.Interval == 0 {
		return collectAndDisplay(config)
	}

	ticker := time.NewTicker(config.Interval)
	defer ticker.Stop()

	attempts := 0

	for {
		err := collectAndDisplay(config)
		if err != nil {
			log.Printf("Collection cycle failed: %v", err)
		}

		attempts++

		if config.Count > 0 && attempts >= config.Count {
			return nil
		}

		<-ticker.C
	}
}

func collectAndDisplay(config Config) error {
	metrics, err := collector.CollectMetrics()
	if err != nil {
		return fmt.Errorf("error collecting metrics: %w", err)
	}

	if config.JSON {
		compact := config.Interval > 0
		return display.PrintMetricsJSON(metrics, compact)
	}

	display.PrintMetrics(metrics)

	return nil
}
