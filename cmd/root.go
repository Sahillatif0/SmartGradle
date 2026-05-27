package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "smartgradle",
	Short: "SmartGradle - Local Gradle Distribution Cache & Version Manager",
	Long: `SmartGradle manages Gradle distributions in a local cache,
reducing duplicate downloads and enabling fast project switching.

Quick Start:
  smartgradle install 8.5    # Download and cache a Gradle version
  smartgradle list           # Show all cached versions
  smartgradle proxy start    # Start proxy server for caching`,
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
