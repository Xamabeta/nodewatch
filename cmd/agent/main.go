package main

import (
	"fmt"
	"log"

	"nodewatch/internal/collector"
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

	const gb = 1024 * 1024 * 1024

	bytesToGiB := func(bytes uint64) float64 {
		return float64(bytes) / float64(gb)
	}

	fmt.Printf("Total de memória: %.2f GiB\n", bytesToGiB(memInfo.Total))
	fmt.Printf("Memória usada: %.2f GiB\n", bytesToGiB(memInfo.Used))
	fmt.Printf("Memória disponível: %.2f GiB\n", bytesToGiB(memInfo.Available))
	fmt.Printf("Percentual de memória usada: %.2f%%\n", memInfo.UsedPercent)

	fmt.Println("-------------------")

	fmt.Println("Swap Memory Information:")

	fmt.Println("-------------------")

	swapInfo, err := collector.CollectSwapInfo()
	if err != nil {
		log.Fatalf("Error collecting swap memory information: %v\n", err)
	}

	fmt.Printf("Total de swap: %.2f GiB\n", bytesToGiB(swapInfo.Total))
	fmt.Printf("Swap usada: %.2f GiB\n", bytesToGiB(swapInfo.Used))
	fmt.Printf("Swap livre: %.2f GiB\n", bytesToGiB(swapInfo.Free))
	fmt.Printf("Percentual de swap usada: %.2f%%\n", swapInfo.UsedPercent)
}
