package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var ciExportCmd = &cobra.Command{
	Use:   "ci-export",
	Short: "Export CI environment variables",
	RunE:  runCIExport,
}

var ciDockerCmd = &cobra.Command{
	Use:   "docker-init",
	Short: "Generate Docker integration snippet",
	RunE:  runCIDocker,
}

func runCIExport(cmd *cobra.Command, args []string) error {
	format, _ := cmd.Flags().GetString("format")

	switch format {
	case "env":
		fmt.Println("# SmartGradle CI Environment Variables")
		fmt.Println("export GRADLE_CACHE_URL=http://localhost:8081")
		fmt.Println("export GRADLE_USER_HOME=/tmp/gradle-cache")
	case "github-actions":
		fmt.Println("# SmartGradle GitHub Actions")
		fmt.Println("env:")
		fmt.Println("  GRADLE_CACHE_URL: http://localhost:8081")
		fmt.Println("  GRADLE_USER_HOME: /tmp/gradle-cache")
	case "gitlab-ci":
		fmt.Println("# SmartGradle GitLab CI")
		fmt.Println("variables:")
		fmt.Println("  GRADLE_CACHE_URL: http://localhost:8081")
		fmt.Println("  GRADLE_USER_HOME: /tmp/gradle-cache")
	default:
		return fmt.Errorf("unknown format: %s (use: env, github-actions, gitlab-ci)", format)
	}

	return nil
}

func runCIDocker(cmd *cobra.Command, args []string) error {
	fmt.Println("# SmartGradle Docker Integration")
	fmt.Println("# Add to your docker-compose.yml:")
	fmt.Println(`
services:
  gradle-cache:
    image:.smartgradle/server:latest
    ports:
      - "8081:8081"
    volumes:
      - gradle-cache:/root/.smartgradle

volumes:
  gradle-cache:`)
	return nil
}

func init() {
	ciExportCmd.Flags().StringP("format", "f", "env", "Export format (env, github-actions, gitlab-ci)")
	ciExportCmd.MarkFlagDirname("format")
	rootCmd.AddCommand(ciExportCmd)
	rootCmd.AddCommand(ciDockerCmd)
}
