package main

import (
	"flag"

	"nodewatch/internal/collector"
	"nodewatch/internal/display"
)

func main() {

	jsonOut := flag.Bool("json", false, "imprime o resultado em JSON")

	flag.Parse()

	if *jsonOut == true {
		display.PrintMetricsJson(collector.Metrics{})
		return
	}

	display.PrintMetrics(collector.Metrics{})

}
