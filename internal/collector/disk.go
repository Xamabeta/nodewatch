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

	if len(parts) == 0 || parts == nil {
		return []DiskInfo{}, errors.New("failed to retrieve disk partitions information")
	}

	ignoreFSTypes := map[string]bool{
		"tmpfs":    true,
		"devtmpfs": true,
		"squashfs": true,
		"overlay":  true,
		"proc":     true,
		"sysfs":    true,
	}

	mounts := make([]DiskInfo, 0, len(parts))

	for _, part := range parts {
		if ignoreFSTypes[part.Fstype] {
			continue
		}
		usage, err := disk.Usage(part.Mountpoint)
		if err != nil {
			return []DiskInfo{}, err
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

	return mounts, nil
}
