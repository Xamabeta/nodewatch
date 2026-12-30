package main

import (
	"flag"
	"log"

	"nodewatch/internal/collector"
	"nodewatch/internal/display"
)

func main() {

	metrics, err := collector.CollectMetrics()
	if err != nil {
		log.Fatalf("Error collecting metrics: %v\n", err)
	}

	jsonOut := flag.Bool("json", false, "imprime o resultado em JSON")

	flag.Parse()

	if *jsonOut == true {
		display.PrintMetricsJSON(metrics)
		return
	}

	display.PrintMetrics(metrics)

}
