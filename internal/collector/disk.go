package collector

import (
	"errors"

	"github.com/shirou/gopsutil/v4/disk"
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

	ignoreFSTypes := IgnoreFSTypes()

	for _, part := range parts {
		if ignoreFSTypes[part.Fstype] {
			continue
		}
		usage, err := disk.Usage(part.Mountpoint)

		if err == nil || usage == nil || usage.Total == 0 {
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

	if len(mounts) == 0 {
		return []DiskInfo{}, errors.New("failed to retrieve disk information")
	}

	return mounts, nil
}

func IgnoreFSTypes() map[string]bool {
	return map[string]bool{
		"tmpfs":    true,
		"devtmpfs": true,
		"squashfs": true,
		"overlay":  true,
		"proc":     true,
		"sysfs":    true,
	}
}
