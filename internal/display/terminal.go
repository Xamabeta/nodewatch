package display

import (
	"fmt"
	"log"

	"nodewatch/internal/collector"
	"nodewatch/internal/serializer"
	"nodewatch/internal/units"
)

func PrintMetrics(metrics collector.Metrics) {
	metrics, err := collector.CollectMetrics()
	if err != nil {
		log.Fatalf("Error collecting metrics: %v\n", err)
	}

	fmt.Printf("NodeWatch Agent v%s\n", metrics.AgentVersion)

	fmt.Println("-------------------")

	fmt.Println("System Information:")

	fmt.Println("-------------------")

	fmt.Printf("Hostname: %s\n", metrics.System.Hostname)
	fmt.Printf("OS: %s\n", metrics.System.OS)
	fmt.Printf("Architecture: %s\n", metrics.System.Architecture)
	fmt.Printf("CPUs: %d\n", metrics.System.CPUs)
	fmt.Printf("Go Version: %s\n", metrics.System.GoVersion)
	fmt.Printf("PID: %d\n", metrics.System.PID)

	fmt.Println("-------------------")

	fmt.Println("CPU Information:")

	fmt.Println("-------------------")

	fmt.Printf("Total de uso CPU: %.2f%%\n", metrics.CPU.TotalUsage)
	fmt.Println("Uso por CPU:")
	for i, usage := range metrics.CPU.PerCPUUsage {
		fmt.Printf("  CPU %d: %.2f%%\n", i, usage)
	}

	fmt.Println("-------------------")

	fmt.Println("Memory Information:")

	fmt.Println("-------------------")

	fmt.Printf("Total de memória: %.2f GiB\n", units.BytesToGiB(metrics.Memory.Total))
	fmt.Printf("Memória usada: %.2f GiB\n", units.BytesToGiB(metrics.Memory.Used))
	fmt.Printf("Memória disponível: %.2f GiB\n", units.BytesToGiB(metrics.Memory.Available))
	fmt.Printf("Percentual de memória usada: %.2f%%\n", metrics.Memory.UsedPercent)

	fmt.Println("-------------------")

	fmt.Println("Swap Memory Information:")

	fmt.Println("-------------------")

	fmt.Printf("Total de swap: %.2f GiB\n", units.BytesToGiB(metrics.Swap.Total))
	fmt.Printf("Swap usada: %.2f GiB\n", units.BytesToGiB(metrics.Swap.Used))
	fmt.Printf("Swap livre: %.2f GiB\n", units.BytesToGiB(metrics.Swap.Free))
	fmt.Printf("Percentual de swap usada: %.2f%%\n", metrics.Swap.UsedPercent)

	fmt.Println("-------------------")

	fmt.Println("Disk Information:")

	fmt.Println("-------------------")

	for _, disk := range metrics.Disks {
		fmt.Printf("Dispositivo: %s\n", disk.Device)
		fmt.Printf("Ponto de montagem: %s\n", disk.Mountpoint)
		fmt.Printf("Sistema de arquivos: %s\n", disk.Fstype)
		fmt.Printf("Total de espaço: %.2f GiB\n", units.BytesToGiB(disk.Total))
		fmt.Printf("Espaço usado: %.2f GiB\n", units.BytesToGiB(disk.Used))
		fmt.Printf("Espaço livre: %.2f GiB\n", units.BytesToGiB(disk.Free))
		fmt.Printf("Percentual de uso: %.2f%%\n", disk.UsedPercent)
		fmt.Println("-------------------")
	}

	fmt.Println("Metrics:")
	fmt.Printf("Timestamp: %s\n", metrics.Timestamp)
	fmt.Printf("Agent Version: %s\n", metrics.AgentVersion)
	fmt.Printf("System Information: %v\n", metrics.System)
	fmt.Printf("CPU Information: %v\n", metrics.CPU)
	fmt.Printf("Memory Information: %v\n", metrics.Memory)
	fmt.Printf("Swap Information: %v\n", metrics.Swap)
	fmt.Printf("Disk Information: %v\n", metrics.Disks)

}

func PrintMetricsJson(metrics collector.Metrics) {
	serializedMetrics, err := serializer.SerializeMetricsDebug(metrics)
	if err != nil {
		log.Fatalf("Error serializing metrics: %v\n", err)
	}

	fmt.Println("Serialized Metrics:")
	fmt.Println(string(serializedMetrics))
}
