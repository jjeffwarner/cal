package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Profile holds persistent user data across sessions.
type Profile struct {
	Name string `json:"name"`
}

func profilePath() (string, error) {
	dir, err := os.UserConfigDir() // ~/Library/Application Support on macOS
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "voice-assistant", "profile.json"), nil
}

// LoadProfile reads the saved profile, or returns an empty one on first run.
func LoadProfile() *Profile {
	path, err := profilePath()
	if err != nil {
		return &Profile{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return &Profile{}
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return &Profile{}
	}
	return &p
}

// SaveProfile writes the profile to disk.
func SaveProfile(p *Profile) error {
	path, err := profilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}