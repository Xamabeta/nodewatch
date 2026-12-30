package main

import (
	"flag"
	"log"

	"nodewatch/internal/collector"
	"nodewatch/internal/display"
)

func main() {

	jsonOut := flag.Bool("json", false, "imprime o resultado em JSON")

	flag.Parse()

	metrics, err := collector.CollectMetrics()
	if err != nil {
		log.Fatalf("Error collecting metrics: %v\n", err)
	}

	if *jsonOut {
		display.PrintMetricsJSON(metrics)
		return
	}

	display.PrintMetrics(metrics)

}
