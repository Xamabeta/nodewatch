package main

import (
	"fmt"
	"log"

	"nodewatch/internal/collector"
	"nodewatch/internal/version"
)

func main() {

	fmt.Printf("NodeWatch Agent v%s\n", version.Version)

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
}
