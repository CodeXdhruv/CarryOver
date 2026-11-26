package cloud

import (
	"os"
	"testing"
)

func TestCloudConfig(t *testing.T) {
	cfg := CloudConfig{
		Provider:    ProviderGDrive,
		RemoteName:  "mygdrive",
		BucketOrDir: "backups/laptop",
	}

	uri := cfg.BuildResticRepoURI()
	expected := "rclone:mygdrive:backups/laptop"
	if uri != expected {
		t.Errorf("expected %s, got %s", expected, uri)
	}

	tmpDir, err := os.MkdirTemp("", "cloud-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	os.Setenv("HOME", tmpDir)
	if err := SaveCloudConfig(cfg); err != nil {
		t.Fatalf("failed to save cloud config: %v", err)
	}

	loaded, err := LoadCloudConfig()
	if err != nil {
		t.Fatalf("failed to load cloud config: %v", err)
	}
	if loaded.RemoteName != cfg.RemoteName {
		t.Errorf("expected remote name %s, got %s", cfg.RemoteName, loaded.RemoteName)
	}
}
