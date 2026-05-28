package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "smartgradle",
	Short: "SmartGradle - Gradle Build Optimizer & Cache Manager",
	Long: `SmartGradle helps optimize Gradle builds and manage distributions.

Quick Start:
  smartgradle profile        # Profile current build
  smartgradle profile quick  # Quick profile with assembleDebug
  smartgradle install 8.5    # Download and cache a Gradle version
  smartgradle list           # Show all cached versions`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print SmartGradle version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("SmartGradle v%s\n", version)
	},
}
