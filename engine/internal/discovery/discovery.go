package discovery

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// InstructionMarker is the content written to .carryover / carryover.json
type InstructionMarker struct {
	Version        string    `json:"version"`
	BackupID       string    `json:"backup_id"`
	CreatedAt      time.Time `json:"created_at"`
	SourceOS       string    `json:"source_os"`
	SourceOSName   string    `json:"source_os_name"`
	SourceVersion  string    `json:"source_version"`
	SourceArch     string    `json:"source_arch"`
	SourcePM       string    `json:"source_package_manager"`
	SourceUser     string    `json:"source_username"`
	RepoPath       string    `json:"repo_path"`
	PublicManifest string    `json:"public_manifest"`
	StorageType    string    `json:"storage_type"` // "usb", "local", "cloud_gdrive", "rclone"
	CloudRemote    string    `json:"cloud_remote,omitempty"`
	Notes          string    `json:"notes,omitempty"`
}

// DiscoveredBackup represents a detected Carryover backup target
type DiscoveredBackup struct {
	Location       string             `json:"location"`       // filesystem path or remote URL
	Type           string             `json:"type"`           // "usb", "local", "cloud"
	Label          string             `json:"label"`          // Human friendly name, e.g. "USB Drive (Cruzer)"
	Instruction    *InstructionMarker `json:"instruction,omitempty"`
	PublicManifest string             `json:"public_manifest_path,omitempty"`
}

// WriteInstructionBundle writes .carryover metadata file and optional restore.sh helper script into dest
func WriteInstructionBundle(dest string, marker InstructionMarker) error {
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	// 1. Write .carryover JSON marker
	data, err := json.MarshalIndent(marker, "", "  ")
	if err != nil {
		return err
	}
	markerFile := filepath.Join(dest, ".carryover")
	if err := os.WriteFile(markerFile, data, 0644); err != nil {
		return err
	}

	// Also write carryover-info.json for visibility on file managers hiding dotfiles
	infoFile := filepath.Join(dest, "carryover-backup.json")
	_ = os.WriteFile(infoFile, data, 0644)

	// 2. Write standalone restore.sh helper script
	shContent := fmt.Sprintf(`#!/usr/bin/env bash
# Carryover Standalone Restore Helper
set -e
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=== Carryover Migration Restore ==="
echo "Backup ID: %s"
echo "Source: %s (%s)"
echo ""

if command -v carryover >/dev/null 2>&1; then
    echo "Starting Carryover restore..."
    exec carryover restore --dest "$DIR"
else
    echo "Carryover binary not found in PATH."
    echo "Install carryover from https://github.com/carryover/carryover or run AppImage:"
    echo "  curl -fsSL https://get.carryover.dev | sh"
    echo "  carryover restore --dest \"$DIR\""
fi
`, marker.BackupID, marker.SourceOSName, marker.SourceVersion)

	scriptFile := filepath.Join(dest, "restore.sh")
	_ = os.WriteFile(scriptFile, []byte(shContent), 0755)

	return nil
}

// ReadInstructionMarker reads .carryover from directory
func ReadInstructionMarker(dir string) (*InstructionMarker, error) {
	markerPath := filepath.Join(dir, ".carryover")
	if _, err := os.Stat(markerPath); os.IsNotExist(err) {
		markerPath = filepath.Join(dir, "carryover-backup.json")
	}

	data, err := os.ReadFile(markerPath)
	if err != nil {
		return nil, err
	}

	var marker InstructionMarker
	if err := json.Unmarshal(data, &marker); err != nil {
		return nil, err
	}
	return &marker, nil
}

// DiscoverBackups scans common removable media locations and local directories
func DiscoverBackups(customSearchPaths ...string) []DiscoveredBackup {
	var results []DiscoveredBackup
	seen := make(map[string]bool)

	// Standard Linux mount locations for USB drives and removable disks
	user := os.Getenv("USER")
	basePaths := []string{
		"/media/" + user,
		"/run/media/" + user,
		"/mnt",
		filepath.Join(os.Getenv("HOME"), "Backups"),
		filepath.Join(os.Getenv("HOME"), "Downloads"),
		filepath.Join(os.Getenv("HOME"), "GoogleDrive"),
		filepath.Join(os.Getenv("HOME"), "gdrive"),
	}
	basePaths = append(basePaths, customSearchPaths...)

	for _, base := range basePaths {
		if base == "" {
			continue
		}
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			fullPath := filepath.Join(base, entry.Name())
			if seen[fullPath] {
				continue
			}

			if isBackupDir(fullPath) {
				seen[fullPath] = true
				marker, _ := ReadInstructionMarker(fullPath)
				backupType := "local"
				if strings.HasPrefix(base, "/media") || strings.HasPrefix(base, "/run/media") || strings.HasPrefix(base, "/mnt") {
					backupType = "usb"
				} else if strings.Contains(strings.ToLower(base), "gdrive") || strings.Contains(strings.ToLower(base), "googledrive") {
					backupType = "cloud"
				}

				label := entry.Name()
				if backupType == "usb" {
					label = fmt.Sprintf("USB Drive: %s", entry.Name())
				}

				pubManifest := filepath.Join(fullPath, "manifest.public.json")
				if _, err := os.Stat(pubManifest); err != nil {
					pubManifest = ""
				}

				results = append(results, DiscoveredBackup{
					Location:       fullPath,
					Type:           backupType,
					Label:          label,
					Instruction:    marker,
					PublicManifest: pubManifest,
				})
			}
		}
	}

	return results
}

func isBackupDir(dir string) bool {
	// Check for .carryover, carryover-backup.json, manifest.public.json, or restic config
	if _, err := os.Stat(filepath.Join(dir, ".carryover")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "carryover-backup.json")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "manifest.public.json")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "config")); err == nil {
		// Also check for restic snapshot dir
		if _, err := os.Stat(filepath.Join(dir, "snapshots")); err == nil {
			return true
		}
	}
	return false
}
