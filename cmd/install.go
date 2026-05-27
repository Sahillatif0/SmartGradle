package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/smartgradle/cli/internal/cache"
	"github.com/smartgradle/cli/internal/distro"
	"github.com/spf13/cobra"
)

func defaultCacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".gradlecache"
	}
	return filepath.Join(home, ".gradlecache")
}

var installCmd = &cobra.Command{
	Use:   "install [version]",
	Short: "Install a Gradle version to cache",
	Args:  cobra.ExactArgs(1),
	RunE:  runInstall,
}

func runInstall(cmd *cobra.Command, args []string) error {
	version := args[0]

	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	if store.HasVersion(version) {
		fmt.Printf("Gradle %s is already cached\n", version)
		return nil
	}

	downloader := distro.NewDownloader()
	result, err := downloader.Download(version, store.DistributionsPath())
	if err != nil {
		return fmt.Errorf("failed to download Gradle %s: %w", version, err)
	}

	versionInfo := cache.VersionInfo{
		Version:    version,
		Filename:   result.Filename,
		Size:       result.Size,
		Checksum:   result.Checksum,
		Downloaded: time.Now(),
	}

	if err := store.AddVersion(versionInfo); err != nil {
		return fmt.Errorf("failed to register version: %w", err)
	}

	fmt.Printf("✓ Installed Gradle %s (%d bytes)\n", version, result.Size)
	return nil
}

func init() {
	rootCmd.AddCommand(installCmd)
}
