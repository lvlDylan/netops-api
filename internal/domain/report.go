package domain

import (
	"encoding/json"
	"time"
)

type Report struct {
	ID            int       `json:"id"`
	SendAt        time.Time `json:"send_at"`
	DeviceID      string    `json:"device_id"`
	UptimeSeconds uint64    `json:"uptime_second"`
	Metrics       Metrics   `json:"metrics"`
}

type Identity struct {
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	Platform     string `json:"platform"`
	Arch         string `json:"arch"`
	CPUCores     int    `json:"cpu_cores"`
	IPAddress    string `json:"ip_address"`
	AgentVersion string `json:"agent_version"`
}

type CPUMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
}

type MemoryMetrics struct {
	UsagePercent float64 `json:"usage_percent"`
	UsedBytes    uint64  `json:"used_bytes"`
	TotalBytes   uint64  `json:"total_bytes"`
}

type DiskMetrics struct {
	MountPoint   string  `json:"mount_point"`
	UsagePercent float64 `json:"usage_percent"`
	UsedBytes    uint64  `json:"used_bytes"`
	TotalBytes   uint64  `json:"total_bytes"`
}

type Metrics struct {
	UptimeSeconds uint64        `json:"uptime_seconds"`
	CPUMetrics    CPUMetrics    `json:"cpu"`
	MemoryMetrics MemoryMetrics `json:"memory"`
	DiskMetrics   []DiskMetrics `json:"disk"`
}
type RegisterMessage struct {
	DeviceID string    `json:"device_id"`
	Identity Identity  `json:"identity"`
	SendAt   time.Time `json:"send_at"`
	Metrics  Metrics   `json:"metrics"`
}

type HeartbeatMessage struct {
	DeviceID      string    `json:"device_id"`
	UptimeSeconds uint64    `json:"uptime"`
	SendAt        time.Time `json:"send_at"`
	Metrics       Metrics   `json:"metrics"`
}

type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
