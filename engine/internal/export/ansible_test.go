package export

import (
	"strings"
	"testing"
	"time"

	"github.com/carryover/carryover/engine/internal/manifest"
)

func TestGenerateAnsiblePlaybook(t *testing.T) {
	m := &manifest.Manifest{
		BackupMeta: manifest.BackupMeta{
			Created: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
			Source: manifest.SourceOS{
				OSID:           "ubuntu",
				OSVersion:      "22.04",
				PackageManager: "apt",
			},
		},
		Apps: manifest.AppSet{
			Apt: []manifest.PkgItem{
				{Name: "git"},
				{Name: "curl"},
			},
			Flatpak: []manifest.FlatpakItem{
				{ID: "org.telegram.desktop"},
			},
		},
	}

	playbook, err := GenerateAnsiblePlaybook(m, "apt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"ansible.builtin.apt:", "git", "curl", "community.general.flatpak:", "org.telegram.desktop"} {
		if !strings.Contains(playbook, want) {
			t.Errorf("playbook missing %q", want)
		}
	}
}

func TestGenerateAnsiblePlaybookNilManifest(t *testing.T) {
	if _, err := GenerateAnsiblePlaybook(nil, "apt"); err == nil {
		t.Fatal("expected error for nil manifest, got nil")
	}
}
