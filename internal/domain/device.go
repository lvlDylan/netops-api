package domain

import "time"

type Device struct {
	ID           string     `json:"id"`
	Hostname     string     `json:"hostname"`
	OS           string     `json:"os"`
	Platform     string     `json:"platform"`
	Arch         string     `json:"arch"`
	AgentVersion string     `json:"agent_version"`
	IPAddress    string     `json:"ip_address"`
	CPUCores     int        `json:"cpu_cores"`
	IsOnline     bool       `json:"is_online"`
	LastSeenAt   *time.Time `json:"last_seen_at"`
}
