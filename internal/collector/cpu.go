package collector

import (
	"log"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

type CPUInfo struct {
	TotalUsage  float64
	PerCPUUsage []float64
}

func CollectCPUInfo() (CPUInfo, error) {

	usoTotal, err := cpu.Percent(time.Second, false)
	if err != nil {
		log.Fatalf("Error collecting CPU information: %v\n", err)
	}

	usoPorCPU, err := cpu.Percent(time.Second, true)
	if err != nil {
		log.Fatalf("Error collecting CPU information: %v\n", err)
	}

	if len(usoTotal) == 0 {
		return CPUInfo{}, nil
	}

	return CPUInfo{
		TotalUsage:  usoTotal[0],
		PerCPUUsage: usoPorCPU,
	}, nil
}
