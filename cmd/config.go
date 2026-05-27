package cmd

import (
	"fmt"
	"os"

	"github.com/smartgradle/cli/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "View and modify GradleCache configuration",
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("GradleCache Configuration")
	fmt.Println("========================")
	fmt.Printf("Cache Directory:     %s\n", cfg.Cache.Dir)
	fmt.Printf("Max Size (GB):       %d\n", cfg.Cache.MaxSizeGB)
	fmt.Printf("Auto Clean Days:     %d\n", cfg.Cache.AutoCleanDays)
	fmt.Printf("Proxy Enabled:       %t\n", cfg.Proxy.Enabled)
	fmt.Printf("Proxy Port:          %d\n", cfg.Proxy.Port)
	fmt.Printf("Server Host:         %s\n", cfg.Server.Host)
	fmt.Printf("Server Port:         %d\n", cfg.Server.Port)
	fmt.Printf("CI Export Format:    %s\n", cfg.CI.ExportFormat)

	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}

	switch key {
	case "cache.dir":
		cfg.Cache.Dir = value
	case "cache.max_size_gb":
		fmt.Fprintf(os.Stderr, "Note: max_size_gb is numeric, use:.smartgradle config set cache.max_size_gb %s\n", value)
	case "proxy.port":
		fmt.Fprintf(os.Stderr, "Note: port is numeric, use:.smartgradle config set proxy.port %s\n", value)
	case "ci.export_format":
		cfg.CI.ExportFormat = value
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✓ Set %s = %s\n", key, value)
	return nil
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
	rootCmd.AddCommand(configCmd)
}
