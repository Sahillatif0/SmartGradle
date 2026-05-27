package cmd

import (
	"fmt"

	"github.com/smartgradle/cli/internal/cache"
	"github.com/spf13/cobra"
)

var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage cache",
}

var cacheStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show cache status",
	RunE:  runCacheStatus,
}

var cacheSizeCmd = &cobra.Command{
	Use:   "size",
	Short: "Show cache size",
	RunE:  runCacheSize,
}

var cacheListCmd = &cobra.Command{
	Use:   "list",
	Short: "List cached versions",
	RunE:  runList,
}

func runCacheStatus(cmd *cobra.Command, args []string) error {
	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	stats, err := store.GetStats()
	if err != nil {
		return fmt.Errorf("failed to get stats: %w", err)
	}

	missing, _ := store.VerifyCacheIntegrity()

	fmt.Println("Cache Status")
	fmt.Println("============")
	fmt.Printf("Total Versions: %d\n", stats.TotalVersions)
	fmt.Printf("Total Size:     %s\n", cache.FormatBytes(stats.TotalSize))
	if !stats.OldestVersion.IsZero() {
		fmt.Printf("Oldest:         %s\n", stats.OldestVersion.Format("2006-01-02"))
	}
	if !stats.NewestVersion.IsZero() {
		fmt.Printf("Newest:         %s\n", stats.NewestVersion.Format("2006-01-02"))
	}
	if len(missing) > 0 {
		fmt.Printf("Missing Files:  %d\n", len(missing))
	} else {
		fmt.Println("Status:          OK")
	}

	return nil
}

func runCacheSize(cmd *cobra.Command, args []string) error {
	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	versions := store.ListVersions()
	total, err := store.GetTotalSize()
	if err != nil {
		return fmt.Errorf("failed to get total size: %w", err)
	}

	fmt.Printf("%s │ %d versions\n", cache.FormatBytes(total), len(versions))
	return nil
}

func init() {
	cacheCmd.AddCommand(cacheStatusCmd)
	cacheCmd.AddCommand(cacheSizeCmd)
	cacheCmd.AddCommand(cacheListCmd)
	rootCmd.AddCommand(cacheCmd)
}
