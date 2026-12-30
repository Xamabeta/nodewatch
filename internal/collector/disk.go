package collector

import (
	"errors"

	"github.com/shirou/gopsutil/v4/disk"
)

type DiskInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fs_type"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"used_percent"`
}

func CollectDiskInfo() ([]DiskInfo, error) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return []DiskInfo{}, err
	}

	mounts := make([]DiskInfo, 0, len(parts))

	ignoreFSTypes := ignoreFSTypes()

	for _, part := range parts {
		if ignoreFSTypes[part.Fstype] {
			continue
		}
		usage, err := disk.Usage(part.Mountpoint)

		if err != nil || usage == nil || usage.Total == 0 {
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

func ignoreFSTypes() map[string]bool {
	return map[string]bool{
		"tmpfs":    true,
		"devtmpfs": true,
		"squashfs": true,
		"overlay":  true,
		"proc":     true,
		"sysfs":    true,
	}
}
