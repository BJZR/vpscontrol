package services

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"vpscontrol/internal/models"
)

func GetSystemMetrics() (*models.SystemMetrics, error) {
	metrics := &models.SystemMetrics{
		Timestamp: time.Now(),
	}

	hostname, _ := os.Hostname()
	metrics.Hostname = hostname

	metrics.OS = runtime.GOOS
	if kout, err := exec.Command("uname", "-r").Output(); err == nil {
		metrics.Kernel = strings.TrimSpace(string(kout))
	}

	uptime, _ := getUptime()
	metrics.Uptime = uptime

	loadAvg, _ := getLoadAverage()
	metrics.LoadAvg = loadAvg

	cpu, _ := getCPUMetrics()
	metrics.CPU = cpu

	ram, _ := getRAMMetrics()
	metrics.RAM = ram

	disk, _ := getDiskMetrics("/")
	metrics.Disk = disk

	net, _ := getNetworkMetrics()
	metrics.Network = net

	return metrics, nil
}

func getUptime() (int64, error) {
	var stat syscall.Sysinfo_t
	if err := syscall.Sysinfo(&stat); err != nil {
		return 0, err
	}
	return int64(stat.Uptime), nil
}

func getLoadAverage() ([]float64, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, err
	}

	parts := strings.Fields(string(data))
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid load average format")
	}

	var loadAvg []float64
	for i := 0; i < 3; i++ {
		val, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return nil, err
		}
		loadAvg = append(loadAvg, val)
	}

	return loadAvg, nil
}

func getCPUMetrics() (models.CPUMetrics, error) {
	metrics := models.CPUMetrics{
		Cores: runtime.NumCPU(),
	}

	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return metrics, err
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				metrics.ModelName = strings.TrimSpace(parts[1])
			}
			break
		}
	}

	cpuPercent, err := getCPUUsage()
	if err == nil {
		metrics.Usage = cpuPercent
	}

	return metrics, nil
}

func getCPUUsage() (float64, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return 0, fmt.Errorf("invalid stat format")
	}

	fields := strings.Fields(lines[0])
	if len(fields) < 5 {
		return 0, fmt.Errorf("invalid cpu line")
	}

	idle1, _ := strconv.ParseUint(fields[4], 10, 64)
	total1 := uint64(0)
	for _, field := range fields[1:] {
		val, _ := strconv.ParseUint(field, 10, 64)
		total1 += val
	}

	time.Sleep(100 * time.Millisecond)

	data2, _ := os.ReadFile("/proc/stat")
	lines2 := strings.Split(string(data2), "\n")
	fields2 := strings.Fields(lines2[0])

	idle2, _ := strconv.ParseUint(fields2[4], 10, 64)
	total2 := uint64(0)
	for _, field := range fields2[1:] {
		val, _ := strconv.ParseUint(field, 10, 64)
		total2 += val
	}

	idleDelta := float64(idle2 - idle1)
	totalDelta := float64(total2 - total1)

	if totalDelta == 0 {
		return 0, nil
	}

	return ((totalDelta - idleDelta) / totalDelta) * 100, nil
}

func getRAMMetrics() (models.RAMMetrics, error) {
	var stat syscall.Sysinfo_t
	if err := syscall.Sysinfo(&stat); err != nil {
		return models.RAMMetrics{}, err
	}

	total := uint64(stat.Totalram) * uint64(stat.Unit)
	free := uint64(stat.Freeram) * uint64(stat.Unit)

	used := total - free
	usage := float64(used) / float64(total) * 100

	return models.RAMMetrics{
		Total: total,
		Used:  used,
		Free:  free,
		Usage: usage,
	}, nil
}

func getDiskMetrics(path string) (models.DiskMetrics, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return models.DiskMetrics{}, err
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free
	usage := float64(used) / float64(total) * 100

	return models.DiskMetrics{
		Total: total,
		Used:  used,
		Free:  free,
		Usage: usage,
	}, nil
}

func getNetworkMetrics() (models.NetworkMetrics, error) {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return models.NetworkMetrics{}, err
	}

	metrics := models.NetworkMetrics{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[0])
				if name == "lo" {
					continue
				}

				fields := strings.Fields(parts[1])
				if len(fields) >= 10 {
					rxBytes, _ := strconv.ParseUint(fields[0], 10, 64)
					txBytes, _ := strconv.ParseUint(fields[8], 10, 64)

					metrics.BytesRecv += rxBytes
					metrics.BytesSent += txBytes

					metrics.Interfaces = append(metrics.Interfaces, models.NetworkInterface{
						Name:      name,
						BytesRecv: rxBytes,
						BytesSent: txBytes,
					})
				}
			}
		}
	}

	return metrics, nil
}

const svDir = "/etc/sv"

func ListServices() ([]models.Service, error) {
	entries, err := os.ReadDir(svDir)
	if err != nil {
		return nil, fmt.Errorf("cannot read /etc/sv: %w", err)
	}

	running := getRunningServices()

	var svcs []models.Service
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		status := "inactive"
		if _, ok := running[name]; ok {
			status = "active"
		}
		svcs = append(svcs, models.Service{
			Name:        name,
			Status:      status,
			ActiveState: status,
			SubState:    "",
			Description: "",
		})
	}

	return svcs, nil
}

func getRunningServices() map[string]bool {
	running := make(map[string]bool)
	out, err := exec.Command("sh", "-c", "ps -eo args= | grep '^runsv ' | awk '{print $2}'").Output()
	if err != nil {
		return running
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			running[name] = true
		}
	}
	return running
}

func ControlService(name, action string) error {
	switch action {
	case "start":
		return exec.Command("sv", "start", name).Run()
	case "stop":
		return exec.Command("sv", "stop", name).Run()
	case "restart":
		return exec.Command("sv", "restart", name).Run()
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}

func GetServiceStatus(name string) (string, error) {
	cmd := exec.Command("sv", "status", name)
	out, err := cmd.Output()
	if err != nil {
		return "unknown", nil
	}
	return strings.TrimSpace(string(out)), nil
}
