package discovery

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInstructionBundle(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "carryover-discovery-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	marker := InstructionMarker{
		Version:       "1.0",
		BackupID:      "snap-test-1234",
		CreatedAt:     time.Now(),
		SourceOS:      "ubuntu",
		SourceOSName:  "Ubuntu 24.04 LTS",
		SourceVersion: "24.04",
		SourceArch:    "x86_64",
		SourcePM:      "apt",
		SourceUser:    "tester",
		RepoPath:      tmpDir,
		StorageType:   "usb",
	}

	if err := WriteInstructionBundle(tmpDir, marker); err != nil {
		t.Fatalf("WriteInstructionBundle failed: %v", err)
	}

	// Verify .carryover exists
	if _, err := os.Stat(filepath.Join(tmpDir, ".carryover")); err != nil {
		t.Errorf("expected .carryover to exist: %v", err)
	}

	// Verify restore.sh exists
	if _, err := os.Stat(filepath.Join(tmpDir, "restore.sh")); err != nil {
		t.Errorf("expected restore.sh to exist: %v", err)
	}

	// Verify read
	loaded, err := ReadInstructionMarker(tmpDir)
	if err != nil {
		t.Fatalf("ReadInstructionMarker failed: %v", err)
	}

	if loaded.BackupID != marker.BackupID {
		t.Errorf("expected backup ID %s, got %s", marker.BackupID, loaded.BackupID)
	}

	// Verify discovery
	parent := filepath.Dir(tmpDir)
	backups := DiscoverBackups(parent)
	found := false
	for _, b := range backups {
		if b.Location == tmpDir {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected to discover backup in %s", tmpDir)
	}
}
