package main

import (
	"nodewatch/internal/collector"
	"nodewatch/internal/display"
)

func main() {

	display.PrintMetrics(collector.Metrics{})

}
