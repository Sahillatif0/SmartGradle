package cmd

import (
	"fmt"

	"github.com/smartgradle/cli/internal/cache"
	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall [version]",
	Short: "Remove a Gradle version from cache",
	Args:  cobra.ExactArgs(1),
	RunE:  runUninstall,
}

func runUninstall(cmd *cobra.Command, args []string) error {
	version := args[0]

	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	if !store.HasVersion(version) {
		return fmt.Errorf("version %s is not cached", version)
	}

	if err := store.RemoveVersion(version); err != nil {
		return fmt.Errorf("failed to remove version: %w", err)
	}

	fmt.Printf("✓ Uninstalled Gradle %s\n", version)
	return nil
}

func init() {
	rootCmd.AddCommand(uninstallCmd)
}
