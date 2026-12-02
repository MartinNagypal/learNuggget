package functions

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StartBackups writes one copy of the database per day into BACKUP_DIR
// (once right away, then every night at 00:00) and deletes copies older than
// BACKUP_RETENTION_DAYS. Without BACKUP_DIR it does nothing.
// It runs in its own goroutine and returns immediately.
func StartBackups() {
	if BackupDir() == "" {
		return
	}
	go func() {
		// Errors are logged inside the functions; the next run tries again.
		CreateBackup()
		DeleteOldBackups()
		for {
			time.Sleep(time.Until(nextMidnight(time.Now())))
			CreateBackup()
			DeleteOldBackups()
		}
	}()
}

// CreateBackup writes learNuggget-YYYY-MM-DD.db into BACKUP_DIR.
// VACUUM INTO makes a consistent copy while the app keeps running (also in WAL mode).
// If today's backup already exists, nothing happens.
func CreateBackup() error {
	db, openErr := openDb()
	if openErr != nil {
		LogError(GetFile(), openErr)
		return openErr
	}

	dir := BackupDir()
	mkdirErr := os.MkdirAll(dir, 0o700)
	if mkdirErr != nil {
		LogError(GetFile(), mkdirErr)
		return mkdirErr
	}

	target := filepath.Join(dir, "learNuggget-"+time.Now().Format("2006-01-02")+".db")
	_, statErr := os.Stat(target)
	if statErr == nil {
		return nil
	}

	_, execErr := db.Exec("VACUUM INTO ?", target)
	if execErr != nil {
		LogError(GetFile(), execErr)
		return execErr
	}
	return nil
}

// DeleteOldBackups removes backups that are older than BACKUP_RETENTION_DAYS.
// Only files named learNuggget-*.db are touched.
func DeleteOldBackups() error {
	dir := BackupDir()
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		LogError(GetFile(), readErr)
		return readErr
	}

	cutoff := time.Now().AddDate(0, 0, -BackupRetentionDays())
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "learNuggget-") || !strings.HasSuffix(name, ".db") {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			LogError(GetFile(), infoErr)
			continue
		}
		if info.ModTime().Before(cutoff) {
			removeErr := os.Remove(filepath.Join(dir, name))
			if removeErr != nil {
				LogError(GetFile(), removeErr)
			}
		}
	}
	return nil
}
