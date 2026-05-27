package distro

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	GradleDistributionURL = "https://services.gradle.org/distributions"
	progressBarWidth       = 40
)

type Downloader struct {
	client *http.Client
}

type DownloadResult struct {
	Filename string
	Size     int64
	Checksum string
	Path     string
}

func NewDownloader() *Downloader {
	return &Downloader{
		client: &http.Client{},
	}
}

type progressWriter struct {
	total   int64
	current int64
	width   int
}

func (pw *progressWriter) Write(p []byte) (n int, err error) {
	n = len(p)
	pw.current += int64(n)
	pw.draw()
	return
}

func (pw *progressWriter) draw() {
	if pw.total == 0 {
		return
	}
	percent := float64(pw.current) / float64(pw.total)
	filled := int(percent * float64(pw.width))
	empty := pw.width - filled

	percentStr := fmt.Sprintf("%3.0f%%", percent*100)
	sizeStr := formatBytes(pw.current)
	totalStr := formatBytes(pw.total)

	bar := strings.Repeat("=", filled) + strings.Repeat(" ", empty)
	fmt.Printf("\r[%s] %s %s / %s", bar, percentStr, sizeStr, totalStr)

	if pw.current >= pw.total {
		fmt.Println()
	}
}

func formatBytes(bytes int64) string {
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

func (d *Downloader) Download(version, destDir string) (*DownloadResult, error) {
	filename := fmt.Sprintf("gradle-%s-bin.zip", version)
	url := fmt.Sprintf("%s/%s", GradleDistributionURL, filename)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	destPath := filepath.Join(destDir, filename)

	if _, err := os.Stat(destPath); err == nil {
		fmt.Printf("Gradle %s already cached\n", version)
		return &DownloadResult{
			Filename: filename,
			Path:     destPath,
		}, nil
	}

	fmt.Printf("Downloading Gradle %s...\n", version)

	resp, err := d.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	totalSize := resp.ContentLength
	pw := &progressWriter{total: totalSize, width: progressBarWidth}

	file, err := os.CreateTemp("", "gradle-*.zip")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	size, err := io.Copy(file, io.MultiWriter(pw))
	if err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := os.Rename(file.Name(), destPath); err != nil {
		return nil, fmt.Errorf("failed to move file to destination: %w", err)
	}

	checksum, err := d.calculateChecksum(destPath)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate checksum: %w", err)
	}

	return &DownloadResult{
		Filename: filename,
		Size:     size,
		Checksum: checksum,
		Path:     destPath,
	}, nil
}

func (d *Downloader) calculateChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return strings.ToLower(hex.EncodeToString(hash.Sum(nil))), nil
}

func (d *Downloader) VerifyChecksum(path, expected string) (bool, error) {
	actual, err := d.calculateChecksum(path)
	if err != nil {
		return false, err
	}
	return actual == strings.ToLower(expected), nil
}
