package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gradlecache/cli/internal/proxy"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start shared cache server for team use",
	RunE:  runServe,
}

func runServe(cmd *cobra.Command, args []string) error {
	port, _ := cmd.Flags().GetInt("port")
	host, _ := cmd.Flags().GetString("host")

	addr := fmt.Sprintf("%s:%d", host, port)
	server := proxy.NewProxyServer(port, "https://services.gradle.org/distributions")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("✓ Starting shared cache server on http://%s\n", addr)
		if err := server.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	<-sigCh
	fmt.Println("\nStopping server...")
	return server.Stop()
}

func init() {
	serveCmd.Flags().IntP("port", "p", 8081, "Server port")
	serveCmd.Flags().StringP("host", "h", "0.0.0.0", "Bind address")
	rootCmd.AddCommand(serveCmd)
}
