package domain

type DiskAverage struct {
	Mountpoint   string `json:"mountpoint"`
	UsagePercent string `json:"usage_percent"`
}

type Average struct {
	ID              int           `json:"id"`
	DeviceID        string        `json:"device_id"`
	PeriodStart     string        `json:"period_start"`
	MemUsagePercent string        `json:"mem_usage_percent"`
	CpuUsagePercent string        `json:"cpu_usage_percent"`
	Disks           []DiskAverage `json:"disks"`
}
