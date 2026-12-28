package main

import (
	"fmt"
	"nodewatch/internal/collector"
)

func main() {

	fmt.Printf("System Information:\n")

	fmt.Printf("----------------\n")

	sysInfo, err := collector.CollectSystemInfo()
	if err != nil {
		fmt.Printf("Error collecting system information: %v\n", err)
		return
	}

	fmt.Printf("Hostname: %s\n", sysInfo.Hostname)
	fmt.Printf("OS: %s\n", sysInfo.OS)
	fmt.Printf("Architecture: %s\n", sysInfo.Architecture)
	fmt.Printf("CPUs: %d\n", sysInfo.CPUs)
	fmt.Printf("Go Version: %s\n", sysInfo.GoVersion)
	fmt.Printf("PID: %d\n", sysInfo.Pid)

}
