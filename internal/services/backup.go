package services

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"time"

	"vpscontrol/internal/models"
)

type BackupService struct {
	DB *sql.DB
}

func NewBackupService(db *sql.DB) *BackupService {
	return &BackupService{DB: db}
}

func (s *BackupService) GetBackups() ([]models.Backup, error) {
	rows, err := s.DB.Query("SELECT id, name, path, size, status, created_at FROM backups ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	backups := make([]models.Backup, 0)
	for rows.Next() {
		var b models.Backup
		if err := rows.Scan(&b.ID, &b.Name, &b.Path, &b.Size, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		backups = append(backups, b)
	}

	return backups, nil
}

func (s *BackupService) CreateBackup(name string) (*models.Backup, error) {
	backupDir := "/var/backups/vpscontrol"
	os.MkdirAll(backupDir, 0755)

	filename := fmt.Sprintf("%s/%s_%s.tar.gz", backupDir, name, time.Now().Format("20060102_150405"))

	cmd := exec.Command("tar", "-czf", filename,
		"--exclude=/proc",
		"--exclude=/sys",
		"--exclude=/tmp",
		"--exclude=/dev",
		"/")

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("error creating backup: %v", err)
	}

	info, _ := os.Stat(filename)
	size := int64(0)
	if info != nil {
		size = info.Size()
	}

	backup := &models.Backup{
		Name:      name,
		Path:      filename,
		Size:      size,
		Status:    "completed",
		CreatedAt: time.Now(),
	}

	_, err := s.DB.Exec(
		"INSERT INTO backups (name, path, size, status) VALUES ($1, $2, $3, $4)",
		backup.Name, backup.Path, backup.Size, backup.Status,
	)
	if err != nil {
		return nil, err
	}

	return backup, nil
}

func (s *BackupService) RestoreBackup(id int) error {
	var backup models.Backup
	err := s.DB.QueryRow("SELECT path FROM backups WHERE id = $1", id).Scan(&backup.Path)
	if err != nil {
		return fmt.Errorf("backup not found")
	}

	cmd := exec.Command("tar", "-xzf", backup.Path, "-C", "/")
	return cmd.Run()
}

func (s *BackupService) DeleteBackup(id int) error {
	var path string
	err := s.DB.QueryRow("SELECT path FROM backups WHERE id = $1", id).Scan(&path)
	if err != nil {
		return fmt.Errorf("backup not found")
	}

	os.Remove(path)

	_, err = s.DB.Exec("DELETE FROM backups WHERE id = $1", id)
	return err
}
