package services

import (
	"bufio"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"vpscontrol/internal/models"
)

func GetSystemLogs(lines int) ([]models.LogEntry, error) {
	entries := []models.LogEntry{}

	dmesgEntries := getDmesgLogs(lines / 2)
	entries = append(entries, dmesgEntries...)

	fileEntries := getLogFileEntries(lines / 2)
	entries = append(entries, fileEntries...)

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Timestamp.After(entries[j].Timestamp)
	})

	if len(entries) > lines {
		entries = entries[:lines]
	}

	return entries, nil
}

func GetServiceLogs(service string, lines int) ([]models.LogEntry, error) {
	logPaths := []string{
		"/var/log/" + service + ".log",
		"/var/log/" + service + "/current",
		"/var/log/sv/" + service + "/current",
	}

	for _, path := range logPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		return parseLogFile(string(data), service, lines), nil
	}

	cmd := exec.Command("dmesg", "--time-format=iso")
	output, err := cmd.Output()
	if err != nil {
		return nil, nil
	}
	return parseDmesgOutput(string(output), service, lines), nil
}

func getDmesgLogs(lines int) []models.LogEntry {
	cmd := exec.Command("dmesg", "--time-format=iso")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	return parseDmesgOutput(string(output), "kernel", lines)
}

func parseDmesgOutput(output, defaultService string, limit int) []models.LogEntry {
	var entries []models.LogEntry
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, " ", 3)
		ts := time.Now()
		msg := line
		service := defaultService

		if len(parts) >= 3 {
			if t, err := time.Parse("2006-01-02T15:04:05-07:00", parts[0]); err == nil {
				ts = t
				msg = parts[2]
			}
		}

		priority := "info"
		if strings.Contains(msg, "error") || strings.Contains(msg, "fail") {
			priority = "err"
		} else if strings.Contains(msg, "warn") {
			priority = "warning"
		}

		entries = append(entries, models.LogEntry{
			Timestamp: ts,
			Service:   service,
			Message:   msg,
			Priority:  priority,
		})

		if len(entries) >= limit {
			break
		}
	}

	return entries
}

func getLogFileEntries(lines int) []models.LogEntry {
	logFiles := []string{
		"/var/log/dmesg.log",
		"/var/log/Xorg.0.log",
		"/var/log/sddm.log",
	}

	var allEntries []models.LogEntry

	for _, path := range logFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		service := strings.TrimSuffix(strings.TrimSuffix(path, ".log"), "/var/log/")
		entries := parseLogFile(string(data), service, lines/3)
		allEntries = append(allEntries, entries...)
	}

	return allEntries
}

func parseLogFile(data, service string, limit int) []models.LogEntry {
	var entries []models.LogEntry
	lines := strings.Split(data, "\n")

	start := len(lines) - limit
	if start < 0 {
		start = 0
	}

	for _, line := range lines[start:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		ts := time.Now()
		msg := line
		priority := "info"

		tsPatterns := []string{
			"2006-01-02T15:04:05",
			"2006/01/02 15:04:05",
			"Jan  2 15:04:05",
			"Mon Jan  2 15:04:05 2006",
		}
		for _, pattern := range tsPatterns {
			if len(line) >= len(pattern) {
				if t, err := time.Parse(pattern, line[:len(pattern)]); err == nil {
					ts = t
					msg = strings.TrimSpace(line[len(pattern):])
					break
				}
			}
		}

		lowerMsg := strings.ToLower(msg)
		if strings.Contains(lowerMsg, "error") || strings.Contains(lowerMsg, "fail") || strings.Contains(lowerMsg, "critical") {
			priority = "err"
		} else if strings.Contains(lowerMsg, "warn") {
			priority = "warning"
		}

		entries = append(entries, models.LogEntry{
			Timestamp: ts,
			Service:   service,
			Message:   msg,
			Priority:  priority,
		})

		if len(entries) >= limit {
			break
		}
	}

	return entries
}

func listLogDirs() []string {
	paths := []string{"/var/log"}
	entries, err := os.ReadDir("/var/log")
	if err != nil {
		return paths
	}
	for _, e := range entries {
		if e.IsDir() {
			paths = append(paths, "/var/log/"+e.Name())
		}
	}
	return paths
}

func GetLogFiles() ([]string, error) {
	var files []string
	dirs := listLogDirs()

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".log") {
				files = append(files, dir+"/"+e.Name())
			}
		}
	}

	n := len(files)
	if n > 20 {
		n = 20
	}

	return files[:n], nil
}

func GetAvailableLines(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return len(strings.Split(string(data), "\n")), nil
}

func ReadLogFile(path string, offset, limit int) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	total := len(lines)

	start := total - offset - limit
	if start < 0 {
		start = 0
	}
	end := start + limit
	if end > total {
		end = total
	}

	return lines[start:end], nil
}

func parseLogLineToEntry(line, service string) models.LogEntry {
	ts := time.Now()
	msg := line
	priority := "info"

	tsPatterns := []string{
		"2006-01-02T15:04:05",
		"2006/01/02 15:04:05",
		"Jan  2 15:04:05",
	}
	for _, pattern := range tsPatterns {
		if len(line) >= len(pattern) {
			if t, err := time.Parse(pattern, line[:len(pattern)]); err == nil {
				ts = t
				msg = strings.TrimSpace(line[len(pattern):])
				break
			}
		}
	}

	lowerMsg := strings.ToLower(msg)
	if strings.Contains(lowerMsg, "error") || strings.Contains(lowerMsg, "fail") {
		priority = "err"
	} else if strings.Contains(lowerMsg, "warn") {
		priority = "warning"
	}

	return models.LogEntry{
		Timestamp: ts,
		Service:   service,
		Message:   msg,
		Priority:  priority,
	}
}

func GetLogLines(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return len(strings.Split(string(data), "\n")), nil
}

func _() { _ = strconv.Itoa(0) }
