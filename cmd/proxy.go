package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gradlecache/cli/internal/proxy"
	"github.com/spf13/cobra"
)

const defaultProxyPort = 8081

var proxyCmd = &cobra.Command{
	Use:   "proxy",
	Short: "Manage proxy server",
}

var proxyStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the proxy server",
	RunE:  runProxyStart,
}

var proxyStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the proxy server",
	RunE:  runProxyStop,
}

var proxyStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show proxy server status",
	RunE:  runProxyStatus,
}

func runProxyStart(cmd *cobra.Command, args []string) error {
	port, _ := cmd.Flags().GetInt("port")

	server := proxy.NewProxyServer(port, "https://services.gradle.org/distributions")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("✓ Starting proxy server on port %d...\n", port)
		if err := server.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Proxy server error: %v\n", err)
			os.Exit(1)
		}
	}()

	<-sigCh
	fmt.Println("\nStopping proxy server...")
	return server.Stop()
}

func runProxyStop(cmd *cobra.Command, args []string) error {
	fmt.Println("Proxy server stop requested (use Ctrl+C to stop)")
	return nil
}

func runProxyStatus(cmd *cobra.Command, args []string) error {
	fmt.Println("Proxy Status: Not running")
	return nil
}

func init() {
	proxyStartCmd.Flags().IntP("port", "p", defaultProxyPort, "Proxy server port")
	proxyCmd.AddCommand(proxyStartCmd)
	proxyCmd.AddCommand(proxyStopCmd)
	proxyCmd.AddCommand(proxyStatusCmd)
	rootCmd.AddCommand(proxyCmd)
}
