package collector

import (
	"nodewatch/internal/version"
	"time"
)

type Metrics struct {
	Timestamp    time.Time    `json:"timestamp"`
	AgentVersion string       `json:"agent_version"`
	System       []SystemInfo `json:"system"`
	CPU          []CPUInfo    `json:"cpu"`
	Memory       []MemoryInfo `json:"memory"`
	Swap         []SwapInfo   `json:"swap"`
	Disk         []DiskInfo   `json:"disk"`
}

func CollectorMetrics() (Metrics, error) {

	systemInfo, err := CollectSystemInfo()
	if err != nil {
		return Metrics{}, err
	}

	cpuInfo, err := CollectCPUInfo()
	if err != nil {
		return Metrics{}, err
	}

	memoryInfo, err := CollectMemoryInfo()
	if err != nil {
		return Metrics{}, err
	}

	swapInfo, err := CollectSwapInfo()
	if err != nil {
		return Metrics{}, err
	}

	diskInfo, err := CollectDiskInfo()
	if err != nil {
		return Metrics{}, err
	}

	return Metrics{
		Timestamp:    time.Now().UTC(),
		AgentVersion: version.Version,
		System:       []SystemInfo{systemInfo},
		CPU:          []CPUInfo{cpuInfo},
		Memory:       []MemoryInfo{memoryInfo},
		Swap:         []SwapInfo{swapInfo},
		Disk:         diskInfo,
	}, nil
}
