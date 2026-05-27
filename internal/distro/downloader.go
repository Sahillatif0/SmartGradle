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

func (d *Downloader) Download(version, destDir string) (*DownloadResult, error) {
	filename := fmt.Sprintf("gradle-%s-bin.zip", version)
	url := fmt.Sprintf("%s/%s", GradleDistributionURL, filename)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	destPath := filepath.Join(destDir, filename)

	if _, err := os.Stat(destPath); err == nil {
		return &DownloadResult{
			Filename: filename,
			Path:     destPath,
		}, nil
	}

	fmt.Printf("Downloading Gradle %s...\n", version)
	fmt.Printf("From: %s\n", url)

	resp, err := d.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	file, err := os.CreateTemp("", "gradle-*.zip")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	writer := os.Stdout
	multi := io.MultiWriter(file, writer)

	size, err := io.Copy(multi, resp.Body)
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
