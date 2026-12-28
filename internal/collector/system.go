package collector

import (
	"os"
	"runtime"
)

type SystemInfo struct {
	Hostname     string
	OS           string
	Architecture string
	CPUs         int
	GoVersion    string
	PID          int
}

func CollectSystemInfo() (SystemInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return SystemInfo{}, err
	}

	return SystemInfo{
		Hostname:     hostname,
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUs:         runtime.NumCPU(),
		GoVersion:    runtime.Version(),
		PID:          os.Getpid(),
	}, nil
}
