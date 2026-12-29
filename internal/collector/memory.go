package collector

import (
	"errors"

	"github.com/shirou/gopsutil/v4/mem"
)

type MemoryInfo struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	UsedPercent float64 `json:"used_percent"`
}

func CollectMemoryInfo() (MemoryInfo, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return MemoryInfo{}, err

	}

	if vm == nil || vm.Total == 0 {
		return MemoryInfo{}, errors.New("failed to retrieve memory information")
	}

	return MemoryInfo{
		Total:       vm.Total,
		Used:        vm.Used,
		Available:   vm.Available,
		UsedPercent: vm.UsedPercent,
	}, nil
}

type SwapInfo struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

func CollectSwapInfo() (SwapInfo, error) {
	swap, err := mem.SwapMemory()
	if err != nil {
		return SwapInfo{}, err
	}
	if swap == nil {
		return SwapInfo{}, errors.New("failed to retrieve swap memory information")
	}

	return SwapInfo{
		Total:       swap.Total,
		Used:        swap.Used,
		Free:        swap.Free,
		UsedPercent: swap.UsedPercent,
	}, nil
}
