package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	VersionRegistryFile = "versions.json"
	DistributionsDir    = "distributions"
)

type VersionInfo struct {
	Version     string    `json:"version"`
	Filename    string    `json:"filename"`
	Size        int64     `json:"size"`
	Checksum    string    `json:"checksum"`
	Downloaded  time.Time `json:"downloaded"`
	LastUsed    time.Time `json:"last_used"`
}

type Store struct {
	BaseDir string
	versions map[string]VersionInfo
}

func NewStore(baseDir string) (*Store, error) {
	s := &Store{
		BaseDir:  baseDir,
		versions: make(map[string]VersionInfo),
	}

	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	if err := s.loadRegistry(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load registry: %w", err)
		}
	}

	return s, nil
}

func (s *Store) DistributionsPath() string {
	return filepath.Join(s.BaseDir, DistributionsDir)
}

func (s *Store) RegistryPath() string {
	return filepath.Join(s.BaseDir, VersionRegistryFile)
}

func (s *Store) loadRegistry() error {
	data, err := os.ReadFile(s.RegistryPath())
	if err != nil {
		return err
	}

	var versions []VersionInfo
	if err := json.Unmarshal(data, &versions); err != nil {
		return err
	}

	s.versions = make(map[string]VersionInfo)
	for _, v := range versions {
		s.versions[v.Version] = v
	}

	return nil
}

func (s *Store) saveRegistry() error {
	versions := make([]VersionInfo, 0, len(s.versions))
	for _, v := range s.versions {
		versions = append(versions, v)
	}

	data, err := json.MarshalIndent(versions, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.RegistryPath(), data, 0644)
}

func (s *Store) AddVersion(info VersionInfo) error {
	s.versions[info.Version] = info
	return s.saveRegistry()
}

func (s *Store) GetVersion(version string) (VersionInfo, bool) {
	info, ok := s.versions[version]
	return info, ok
}

func (s *Store) RemoveVersion(version string) error {
	info, ok := s.versions[version]
	if !ok {
		return fmt.Errorf("version %s not found in cache", version)
	}

	distPath := filepath.Join(s.DistributionsPath(), info.Filename)
	if err := os.Remove(distPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove distribution file: %w", err)
	}

	delete(s.versions, version)
	return s.saveRegistry()
}

func (s *Store) ListVersions() []VersionInfo {
	versions := make([]VersionInfo, 0, len(s.versions))
	for _, v := range s.versions {
		versions = append(versions, v)
	}
	return versions
}

func (s *Store) HasVersion(version string) bool {
	_, ok := s.versions[version]
	return ok
}

func (s *Store) GetDistPath(version string) (string, error) {
	info, ok := s.versions[version]
	if !ok {
		return "", fmt.Errorf("version %s not found", version)
	}
	return filepath.Join(s.DistributionsPath(), info.Filename), nil
}

func (s *Store) UpdateLastUsed(version string) error {
	info, ok := s.versions[version]
	if !ok {
		return fmt.Errorf("version %s not found", version)
	}
	info.LastUsed = time.Now()
	s.versions[version] = info
	return s.saveRegistry()
}
