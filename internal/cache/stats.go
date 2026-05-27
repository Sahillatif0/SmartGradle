package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Stats struct {
	TotalVersions int
	TotalSize     int64
	OldestVersion time.Time
	NewestVersion time.Time
}

func (s *Store) GetStats() (*Stats, error) {
	versions := s.ListVersions()
	if len(versions) == 0 {
		return &Stats{}, nil
	}

	stats := &Stats{
		TotalVersions: len(versions),
	}

	for _, v := range versions {
		stats.TotalSize += v.Size
		if stats.OldestVersion.IsZero() || v.Downloaded.Before(stats.OldestVersion) {
			stats.OldestVersion = v.Downloaded
		}
		if v.Downloaded.After(stats.NewestVersion) {
			stats.NewestVersion = v.Downloaded
		}
	}

	return stats, nil
}

func (s *Store) GetTotalSize() (int64, error) {
	var total int64
	versions := s.ListVersions()
	for _, v := range versions {
		total += v.Size
	}
	return total, nil
}

func (s *Store) CleanOlderThan(days int) (int, int64, error) {
	versions := s.ListVersions()
	cutoff := time.Now().AddDate(0, 0, -days)

	removed := 0
	freed := int64(0)

	for _, v := range versions {
		if v.Downloaded.Before(cutoff) {
			freed += v.Size
			if err := s.RemoveVersion(v.Version); err != nil {
				return removed, freed, err
			}
			removed++
		}
	}

	return removed, freed, nil
}

func (s *Store) CleanKeepMostRecent(count int) (int, int64, error) {
	versions := s.ListVersions()
	if len(versions) <= count {
		return 0, 0, nil
	}

	type versionWithTime struct {
		version VersionInfo
		time    time.Time
	}

	sorted := make([]versionWithTime, len(versions))
	for i, v := range versions {
		sorted[i] = versionWithTime{v, v.Downloaded}
	}

	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].time.After(sorted[i].time) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	removed := 0
	freed := int64(0)

	for i := count; i < len(sorted); i++ {
		freed += sorted[i].version.Size
		if err := s.RemoveVersion(sorted[i].version.Version); err != nil {
			return removed, freed, err
		}
		removed++
	}

	return removed, freed, nil
}

func (s *Store) CleanAll() error {
	versions := s.ListVersions()
	for _, v := range versions {
		if err := s.RemoveVersion(v.Version); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) VerifyCacheIntegrity() ([]string, error) {
	var missing []string
	versions := s.ListVersions()

	for _, v := range versions {
		path := filepath.Join(s.DistributionsPath(), v.Filename)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			missing = append(missing, v.Version)
		}
	}

	return missing, nil
}

func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
