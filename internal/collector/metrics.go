package collector

import (
	"nodewatch/internal/version"
	"time"
)

type Metrics struct {
	Timestamp    time.Time  `json:"timestamp"`
	AgentVersion string     `json:"agent_version"`
	System       SystemInfo `json:"system"`
	CPU          CPUInfo    `json:"cpu"`
	Memory       MemoryInfo `json:"memory"`
	Swap         SwapInfo   `json:"swap"`
	Disks        []DiskInfo `json:"disks"`
}

func CollectMetrics() (Metrics, error) {
	systemInfo, err := CollectSystemInfo()
	if err != nil {
		return Metrics{}, err
	}

	cpuInfo, err := CollectCPUInfo()
	if err != nil {
		return Metrics{}, err
	}

	infoMemory, err := CollectMemoryInfo()
	if err != nil {
		return Metrics{}, err
	}

	infoSwap, err := CollectSwapInfo()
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
		System:       systemInfo,
		CPU:          cpuInfo,
		Memory:       infoMemory,
		Swap:         infoSwap,
		Disks:        diskInfo,
	}, nil
}
