package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/gradlecache/cli/internal/cache"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all cached Gradle versions",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	store, err := cache.NewStore(defaultCacheDir())
	if err != nil {
		return fmt.Errorf("failed to initialize cache store: %w", err)
	}

	versions := store.ListVersions()
	if len(versions) == 0 {
		fmt.Println("No Gradle versions cached")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "VERSION\tSIZE\tDOWNLOADED")
	fmt.Fprintln(writer, "-------\t----\t----------")

	for _, v := range versions {
		sizeStr := formatBytes(v.Size)
		dateStr := v.Downloaded.Format("2006-01-02")
		fmt.Fprintf(writer, "%s\t%s\t%s\n", v.Version, sizeStr, dateStr)
	}

	writer.Flush()
	return nil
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

func init() {
	rootCmd.AddCommand(listCmd)
}
