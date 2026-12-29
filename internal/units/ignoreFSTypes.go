package units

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
