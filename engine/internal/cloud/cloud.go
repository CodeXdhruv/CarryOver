package cloud

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ProviderType identifies the cloud storage backend
type ProviderType string

const (
	ProviderGDrive ProviderType = "gdrive"
	ProviderRclone ProviderType = "rclone"
	ProviderS3     ProviderType = "s3"
)

// CloudConfig stores configuration or credentials for remote cloud backup
type CloudConfig struct {
	Provider    ProviderType `json:"provider"`
	RemoteName  string       `json:"remote_name"` // e.g. "gdrive", "my-s3"
	BucketOrDir string       `json:"bucket_dir"`  // e.g. "carryover-backups"
	AuthToken   string       `json:"auth_token,omitempty"`
	ConfigPath  string       `json:"config_path,omitempty"`
}

// CloudRemoteStatus reports health and connectivity to remote cloud
type CloudRemoteStatus struct {
	Connected   bool   `json:"connected"`
	Provider    string `json:"provider"`
	RemoteURI   string `json:"remote_uri"`
	Message     string `json:"message"`
	RcloneFound bool   `json:"rclone_found"`
}

// BuildResticRepoURI formats the restic repository string for the cloud provider
func (c *CloudConfig) BuildResticRepoURI() string {
	switch c.Provider {
	case ProviderGDrive:
		remote := c.RemoteName
		if remote == "" {
			remote = "gdrive"
		}
		path := strings.Trim(c.BucketOrDir, "/")
		if path == "" {
			path = "carryover-backup"
		}
		return fmt.Sprintf("rclone:%s:%s", remote, path)
	case ProviderS3:
		path := strings.Trim(c.BucketOrDir, "/")
		return fmt.Sprintf("s3:%s", path)
	default:
		return fmt.Sprintf("rclone:%s:%s", c.RemoteName, c.BucketOrDir)
	}
}

// CheckCloudEnvironment audits if rclone, oauth token, or local sync is present
func CheckCloudEnvironment(cfg CloudConfig) CloudRemoteStatus {
	// If authenticated via token or config
	if cfg.AuthToken == "" {
		if saved, err := LoadCloudConfig(); err == nil && saved != nil {
			if saved.Provider == cfg.Provider && saved.AuthToken != "" {
				cfg.AuthToken = saved.AuthToken
			}
		}
	}

	_, err := exec.LookPath("rclone")
	rcloneFound := err == nil

	uri := cfg.BuildResticRepoURI()

	userHome := os.Getenv("HOME")
	gdriveLocal := filepath.Join(userHome, "GoogleDrive", "carryover-backup")

	if !rcloneFound {
		// Check if user has mounted Google Drive locally (e.g. ~/GoogleDrive or ~/gdrive)
		if _, err := os.Stat(filepath.Join(userHome, "GoogleDrive")); err == nil {
			return CloudRemoteStatus{
				Connected:   true,
				Provider:    string(cfg.Provider),
				RemoteURI:   gdriveLocal,
				Message:     "Found local Google Drive directory mounted",
				RcloneFound: false,
			}
		}

		if cfg.AuthToken != "" {
			return CloudRemoteStatus{
				Connected:   true,
				Provider:    string(cfg.Provider),
				RemoteURI:   gdriveLocal,
				Message:     "Google Drive authenticated (OAuth2 linked)",
				RcloneFound: false,
			}
		}

		return CloudRemoteStatus{
			Connected:   false,
			Provider:    string(cfg.Provider),
			RemoteURI:   uri,
			Message:     "Authentication or rclone required for Google Drive sync",
			RcloneFound: false,
		}
	}

	// If rclone is installed, check if remote is configured
	cmd := exec.Command("rclone", "listremotes")
	output, err := cmd.Output()
	if err == nil {
		remotes := strings.Split(string(output), "\n")
		target := cfg.RemoteName + ":"
		hasRemote := false
		for _, r := range remotes {
			if strings.TrimSpace(r) == target {
				hasRemote = true
				break
			}
		}
		if hasRemote {
			return CloudRemoteStatus{
				Connected:   true,
				Provider:    string(cfg.Provider),
				RemoteURI:   uri,
				Message:     fmt.Sprintf("rclone remote '%s' configured and ready", cfg.RemoteName),
				RcloneFound: true,
			}
		}
	}

	return CloudRemoteStatus{
		Connected:   true,
		Provider:    string(cfg.Provider),
		RemoteURI:   uri,
		Message:     "rclone detected; remote configuration can be linked",
		RcloneFound: true,
	}
}

// GetDefaultCloudConfigFile returns path to carryover cloud settings
func GetDefaultCloudConfigFile() string {
	configDir := filepath.Join(os.Getenv("HOME"), ".config", "carryover")
	_ = os.MkdirAll(configDir, 0755)
	return filepath.Join(configDir, "cloud.json")
}

// SaveCloudConfig persists cloud destination
func SaveCloudConfig(cfg CloudConfig) error {
	p := GetDefaultCloudConfigFile()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

// LoadCloudConfig reads saved cloud config
func LoadCloudConfig() (*CloudConfig, error) {
	p := GetDefaultCloudConfigFile()
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var cfg CloudConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
