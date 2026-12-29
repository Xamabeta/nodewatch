package main

import (
	"fmt"
	"log"

	"nodewatch/internal/collector"
	"nodewatch/internal/serializer"
	"nodewatch/internal/units"
	"nodewatch/internal/version"
)

func main() {

	fmt.Printf("NodeWatch Agent v%s\n", version.Version)

	fmt.Println("-------------------")

	fmt.Println("System Information:")

	fmt.Println("-------------------")

	sysInfo, err := collector.CollectSystemInfo()
	if err != nil {
		log.Fatalf("Error collecting system information: %v\n", err)
	}

	fmt.Printf("Hostname: %s\n", sysInfo.Hostname)
	fmt.Printf("OS: %s\n", sysInfo.OS)
	fmt.Printf("Architecture: %s\n", sysInfo.Architecture)
	fmt.Printf("CPUs: %d\n", sysInfo.CPUs)
	fmt.Printf("Go Version: %s\n", sysInfo.GoVersion)
	fmt.Printf("PID: %d\n", sysInfo.PID)

	fmt.Println("-------------------")

	fmt.Println("CPU Information:")

	fmt.Println("-------------------")

	cpuInfo, err := collector.CollectCPUInfo()
	if err != nil {
		log.Fatalf("Error collecting CPU information: %v\n", err)
	}

	fmt.Printf("Total de uso CPU: %.2f%%\n", cpuInfo.TotalUsage)
	fmt.Println("Uso por CPU:")
	for i, usage := range cpuInfo.PerCPUUsage {
		fmt.Printf("  CPU %d: %.2f%%\n", i, usage)
	}

	fmt.Println("-------------------")

	fmt.Println("Memory Information:")

	fmt.Println("-------------------")

	memInfo, err := collector.CollectMemoryInfo()
	if err != nil {
		log.Fatalf("Error collecting memory information: %v\n", err)
	}

	fmt.Printf("Total de memória: %.2f GiB\n", units.BytesToGiB(memInfo.Total))
	fmt.Printf("Memória usada: %.2f GiB\n", units.BytesToGiB(memInfo.Used))
	fmt.Printf("Memória disponível: %.2f GiB\n", units.BytesToGiB(memInfo.Available))
	fmt.Printf("Percentual de memória usada: %.2f%%\n", memInfo.UsedPercent)

	fmt.Println("-------------------")

	fmt.Println("Swap Memory Information:")

	fmt.Println("-------------------")

	swapInfo, err := collector.CollectSwapInfo()
	if err != nil {
		log.Fatalf("Error collecting swap memory information: %v\n", err)
	}

	fmt.Printf("Total de swap: %.2f GiB\n", units.BytesToGiB(swapInfo.Total))
	fmt.Printf("Swap usada: %.2f GiB\n", units.BytesToGiB(swapInfo.Used))
	fmt.Printf("Swap livre: %.2f GiB\n", units.BytesToGiB(swapInfo.Free))
	fmt.Printf("Percentual de swap usada: %.2f%%\n", swapInfo.UsedPercent)

	fmt.Println("-------------------")

	fmt.Println("Disk Information:")

	fmt.Println("-------------------")

	diskInfo, err := collector.CollectDiskInfo()
	if err != nil {
		log.Fatalf("Error collecting disk information: %v\n", err)
	}

	for _, disk := range diskInfo {
		fmt.Printf("Dispositivo: %s\n", disk.Device)
		fmt.Printf("Ponto de montagem: %s\n", disk.Mountpoint)
		fmt.Printf("Sistema de arquivos: %s\n", disk.Fstype)
		fmt.Printf("Total de espaço: %.2f GiB\n", units.BytesToGiB(disk.Total))
		fmt.Printf("Espaço usado: %.2f GiB\n", units.BytesToGiB(disk.Used))
		fmt.Printf("Espaço livre: %.2f GiB\n", units.BytesToGiB(disk.Free))
		fmt.Printf("Percentual de uso: %.2f%%\n", disk.UsedPercent)
		fmt.Println("-------------------")
	}

	metrics, err := collector.CollectorMetrics()
	if err != nil {
		log.Fatalf("Error collecting metrics: %v\n", err)
	}

	fmt.Println("Metrics:")
	fmt.Printf("Timestamp: %s\n", metrics.Timestamp)
	fmt.Printf("Agent Version: %s\n", metrics.AgentVersion)
	fmt.Printf("System Information: %d\n", len(metrics.System))
	fmt.Printf("CPU Information: %d\n", len(metrics.CPU))
	fmt.Printf("Memory Information: %d\n", len(metrics.Memory))
	fmt.Printf("Swap Information: %d\n", len(metrics.Swap))
	fmt.Printf("Disk Information: %d\n", len(metrics.Disk))

	serializedMetrics, err := serializer.SerializeMetricsDebug(metrics)
	if err != nil {
		log.Fatalf("Error serializing metrics: %v\n", err)
	}

	fmt.Println("Serialized Metrics:")
	fmt.Println(string(serializedMetrics))

}
