package collector

import (
	"os"
	"runtime"
)

type SystemCollector struct {
	Hostname     string
	OS           string
	Architecture string
	CPUs         int
	GoVersion    string
	Pid          int
}

func CollectSystemInfo() (SystemCollector, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return SystemCollector{}, err
	}

	return SystemCollector{
		Hostname:     hostname,
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUs:         runtime.NumCPU(),
		GoVersion:    runtime.Version(),
		Pid:          os.Getpid(),
	}, nil
}
