package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gradlecache/cli/internal/cache"
	"github.com/gradlecache/cli/internal/distro"
	"github.com/gradlecache/cli/internal/wrapper"
	"github.com/spf13/cobra"
)

var precacheCmd = &cobra.Command{
	Use:   "precache [path]",
	Short: "Pre-cache Gradle versions for a project",
	Args:  cobra.ExactArgs(1),
	RunE:  runPrecache,
}

func runPrecache(cmd *cobra.Command, args []string) error {
	projectPath := args[0]

	if _, err := os.Stat(projectPath); os.IsNotExist(err) {
		return fmt.Errorf("project path does not exist: %s", projectPath)
	}

	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	wrapperPath, err := wrapper.FindWrapperProperties(absPath)
	if err != nil {
		return fmt.Errorf("failed to find wrapper properties: %w", err)
	}

	wp, err := wrapper.ParseWrapperProperties(wrapperPath)
	if err != nil {
		return fmt.Errorf("failed to parse wrapper properties: %w", err)
	}

	fmt.Printf("Found Gradle version: %s\n", wp.Version)

	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	if store.HasVersion(wp.Version) {
		fmt.Printf("Gradle %s is already cached\n", wp.Version)
		return nil
	}

	downloader := distro.NewDownloader()
	result, err := downloader.Download(wp.Version, store.DistributionsPath())
	if err != nil {
		return fmt.Errorf("failed to download Gradle %s: %w", wp.Version, err)
	}

	versionInfo := cache.VersionInfo{
		Version:    wp.Version,
		Filename:   result.Filename,
		Size:       result.Size,
		Checksum:   result.Checksum,
		Downloaded: time.Now(),
	}

	if err := store.AddVersion(versionInfo); err != nil {
		return fmt.Errorf("failed to register version: %w", err)
	}

	fmt.Printf("✓ Pre-cached Gradle %s\n", wp.Version)
	return nil
}

func init() {
	rootCmd.AddCommand(precacheCmd)
}
