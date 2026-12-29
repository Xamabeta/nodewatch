package collector

import (
	"github.com/shirou/gopsutil/v4/disk"

	"nodewatch/internal/units"
)

type DiskInfo struct {
	Device      string
	Mountpoint  string
	Fstype      string
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

func CollectDiskInfo() ([]DiskInfo, error) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return []DiskInfo{}, err
	}

	mounts := make([]DiskInfo, 0, len(parts))

	for _, part := range parts {
		if units.IgnoreFSTypes()[part.Fstype] {
			continue
		}
		usage, err := disk.Usage(part.Mountpoint)
		if err != nil {
			return []DiskInfo{}, err
		}

		if usage == nil || usage.Total == 0 {
			continue
		}

		mounts = append(mounts, DiskInfo{
			Device:      part.Device,
			Mountpoint:  part.Mountpoint,
			Fstype:      part.Fstype,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
		})
	}

	if mounts == nil {
		mounts = make([]DiskInfo, 0)
	}

	return mounts, nil
}
