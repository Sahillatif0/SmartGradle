package cmd

import (
	"fmt"

	"github.com/gradlecache/cli/internal/cache"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean cached Gradle distributions",
}

var cleanOlderThanCmd = &cobra.Command{
	Use:   "older-than [days]",
	Short: "Clean versions not used in N days",
	Args:  cobra.ExactArgs(1),
	RunE:  runCleanOlderThan,
}

var cleanKeepCmd = &cobra.Command{
	Use:   "keep [count]",
	Short: "Keep only N most recent versions",
	Args:  cobra.ExactArgs(1),
	RunE:  runCleanKeep,
}

var cleanAllCmd = &cobra.Command{
	Use:   "all",
	Short: "Clean all cached versions",
	RunE:  runCleanAll,
}

func runCleanOlderThan(cmd *cobra.Command, args []string) error {
	var days int
	if _, err := fmt.Sscanf(args[0], "%d", &days); err != nil {
		return fmt.Errorf("invalid days value: %w", err)
	}

	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	removed, freed, err := store.CleanOlderThan(days)
	if err != nil {
		return fmt.Errorf("failed to clean cache: %w", err)
	}

	fmt.Printf("✓ Removed %d versions (freed %s)\n", removed, cache.FormatBytes(freed))
	return nil
}

func runCleanKeep(cmd *cobra.Command, args []string) error {
	var count int
	if _, err := fmt.Sscanf(args[0], "%d", &count); err != nil {
		return fmt.Errorf("invalid count value: %w", err)
	}

	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	removed, freed, err := store.CleanKeepMostRecent(count)
	if err != nil {
		return fmt.Errorf("failed to clean cache: %w", err)
	}

	fmt.Printf("✓ Kept %d most recent versions, removed %d (freed %s)\n", count, removed, cache.FormatBytes(freed))
	return nil
}

func runCleanAll(cmd *cobra.Command, args []string) error {
	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	versions := store.ListVersions()
	if len(versions) == 0 {
		fmt.Println("Cache is already empty")
		return nil
	}

	if err := store.CleanAll(); err != nil {
		return fmt.Errorf("failed to clean cache: %w", err)
	}

	fmt.Printf("✓ Cleaned %d cached versions\n", len(versions))
	return nil
}

func init() {
	cleanCmd.AddCommand(cleanOlderThanCmd)
	cleanCmd.AddCommand(cleanKeepCmd)
	cleanCmd.AddCommand(cleanAllCmd)
	rootCmd.AddCommand(cleanCmd)
}
