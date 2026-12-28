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
		return
	}

	fmt.Printf("Hostname: %s\n", sysInfo.Hostname)
	fmt.Printf("OS: %s\n", sysInfo.OS)
	fmt.Printf("Architecture: %s\n", sysInfo.Architecture)
	fmt.Printf("CPUs: %d\n", sysInfo.CPUs)
	fmt.Printf("Go Version: %s\n", sysInfo.GoVersion)
	fmt.Printf("PID: %d\n", sysInfo.PID)

}
