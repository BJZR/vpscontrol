package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SystemMetrics struct {
	CPU       CPUMetrics     `json:"cpu"`
	RAM       RAMMetrics     `json:"ram"`
	Disk      DiskMetrics    `json:"disk"`
	Network   NetworkMetrics `json:"network"`
	LoadAvg   []float64      `json:"load_avg"`
	Uptime    int64          `json:"uptime"`
	Hostname  string         `json:"hostname"`
	OS        string         `json:"os"`
	Kernel    string         `json:"kernel"`
	Timestamp time.Time      `json:"timestamp"`
}

type CPUMetrics struct {
	Usage     float64 `json:"usage"`
	Cores     int     `json:"cores"`
	ModelName string  `json:"model_name"`
}

type RAMMetrics struct {
	Total uint64  `json:"total"`
	Used  uint64  `json:"used"`
	Free  uint64  `json:"free"`
	Usage float64 `json:"usage"`
}

type DiskMetrics struct {
	Total uint64  `json:"total"`
	Used  uint64  `json:"used"`
	Free  uint64  `json:"free"`
	Usage float64 `json:"usage"`
}

type NetworkMetrics struct {
	BytesSent  uint64             `json:"bytes_sent"`
	BytesRecv  uint64             `json:"bytes_recv"`
	Interfaces []NetworkInterface `json:"interfaces"`
}

type NetworkInterface struct {
	Name      string `json:"name"`
	BytesSent uint64 `json:"bytes_sent"`
	BytesRecv uint64 `json:"bytes_recv"`
}

type Service struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	ActiveState string `json:"active_state"`
	SubState    string `json:"sub_state"`
	Description string `json:"description"`
	LoadState   string `json:"load_state"`
}

type SSHUser struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	HomeDir   string    `json:"home_dir"`
	Shell     string    `json:"shell"`
	GroupID   int       `json:"group_id"`
	CreatedAt time.Time `json:"created_at"`
}

type FirewallRule struct {
	ID       int    `json:"id"`
	Rule     string `json:"rule"`
	Action   string `json:"action"`
	Protocol string `json:"protocol"`
	Port     string `json:"port"`
	Source   string `json:"source"`
	Comment  string `json:"comment"`
}

type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Message   string    `json:"message"`
	Priority  string    `json:"priority"`
}

type Backup struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Size      int64     `json:"size"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type FileEntry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	Mode    string    `json:"mode"`
	IsDir   bool      `json:"is_dir"`
	ModTime time.Time `json:"mod_time"`
	Owner   string    `json:"owner"`
}
