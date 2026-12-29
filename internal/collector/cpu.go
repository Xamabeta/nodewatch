package collector

import (
	"errors"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

type CPUInfo struct {
	TotalUsage  float64   `json:"total_usage"`
	PerCPUUsage []float64 `json:"per_cpu_usage"`
}

func CollectCPUInfo() (CPUInfo, error) {

	usoTotal, err := cpu.Percent(time.Second, false)
	if err != nil {
		return CPUInfo{}, err
	}

	usoPorCPU, err := cpu.Percent(time.Second, true)
	if err != nil {
		return CPUInfo{}, err
	}

	if len(usoTotal) == 0 {
		return CPUInfo{}, errors.New("failed to retrieve total CPU usage")
	}

	if len(usoPorCPU) == 0 {
		return CPUInfo{}, errors.New("failed to retrieve per-CPU usage")
	}

	return CPUInfo{
		TotalUsage:  usoTotal[0],
		PerCPUUsage: usoPorCPU,
	}, nil
}
