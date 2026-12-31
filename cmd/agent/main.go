package main

import (
	"flag"
	"log"

	"nodewatch/internal/agent"
)

func main() {

	jsonOut := flag.Bool("json", false, "imprime o resultado em JSON")
	interval := flag.Duration("interval", 0, "Intervalo entre coletas (ex: 10s, 1m)")
	count := flag.Int("count", 0, "Quantas vezes vai consultar")

	flag.Parse()

	err := agent.Run(agent.Config{
		Interval: *interval,
		JSON:     *jsonOut,
		Count:    *count,
	})

	if err != nil {
		log.Fatalf("Agent execution failed: %v", err)
	}
}
