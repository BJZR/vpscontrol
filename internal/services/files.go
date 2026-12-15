package services

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"vpscontrol/internal/models"
)

func GetSSHUsers() ([]models.SSHUser, error) {
	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return nil, err
	}

	var users []models.SSHUser
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		parts := strings.Split(line, ":")
		if len(parts) >= 7 {
			uid, _ := strconv.Atoi(parts[2])
			if uid >= 1000 || uid == 0 {
				homeDir := parts[5]
				shell := parts[6]

				if !strings.Contains(shell, "nologin") && !strings.Contains(shell, "false") {
					info, _ := os.Stat(homeDir)
					var modTime time.Time
					if info != nil {
						modTime = info.ModTime()
					}

					users = append(users, models.SSHUser{
						Username:  parts[0],
						HomeDir:   homeDir,
						Shell:     shell,
						GroupID:   uid,
						CreatedAt: modTime,
					})
				}
			}
		}
	}

	return users, nil
}

func CreateSSHUser(username, password string) error {
	cmd := exec.Command("useradd", "-m", "-s", "/bin/bash", username)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error creating user: %v", err)
	}

	cmd = exec.Command("chpasswd")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("%s:%s", username, password))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error setting password: %v", err)
	}

	return nil
}

func DeleteSSHUser(username string) error {
	cmd := exec.Command("userdel", "-r", username)
	return cmd.Run()
}

func GetFilesystemUsage(path string) (total, used, free uint64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, 0, 0, err
	}

	total = stat.Blocks * uint64(stat.Bsize)
	free = stat.Bfree * uint64(stat.Bsize)
	used = total - free
	return
}

func ListDirectory(path string) ([]models.FileEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var files []models.FileEntry
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		fullPath := filepath.Join(path, entry.Name())

		owner := ""
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			u, err := user.LookupId(strconv.Itoa(int(stat.Uid)))
			if err == nil {
				owner = u.Username
			}
		}

		files = append(files, models.FileEntry{
			Name:    entry.Name(),
			Path:    fullPath,
			Size:    info.Size(),
			Mode:    info.Mode().String(),
			IsDir:   entry.IsDir(),
			ModTime: info.ModTime(),
			Owner:   owner,
		})
	}

	return files, nil
}

func GetFileContent(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func WriteFileContent(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func CreateDirectory(path string) error {
	return os.MkdirAll(path, 0755)
}

func DeletePath(path string) error {
	return os.RemoveAll(path)
}

func UploadFile(path string, content []byte) error {
	return os.WriteFile(path, content, 0644)
}
