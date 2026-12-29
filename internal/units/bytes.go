package units

const bytesPerGiB = 1024 * 1024 * 1024

func BytesToGiB(bytes uint64) float64 {
	return float64(bytes) / float64(bytesPerGiB)
}
