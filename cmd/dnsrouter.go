package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/net2share/dnstm/internal/config"
	"github.com/net2share/dnstm/internal/dnsrouter"
	"github.com/net2share/dnstm/internal/network"
	"github.com/spf13/cobra"
)

var dnsrouterCmd = &cobra.Command{
	Use:    "dnsrouter",
	Short:  "DNS router commands",
	Hidden: true,
}

var dnsrouterServeConfigDir string

var dnsrouterServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the DNS router server",
	RunE:  runDNSRouterServe,
}

func init() {
	rootCmd.AddCommand(dnsrouterCmd)
	// Lets deployments that keep dnstm's config outside the compiled-in
	// /etc/dnstm default (e.g. Hiddify Manager, which renders
	// config.json into its own managed directory tree) point serve at
	// it directly, instead of silently falling back to config.Load()'s
	// hardcoded path.
	dnsrouterServeCmd.Flags().StringVarP(&dnsrouterServeConfigDir, "config-dir", "C", config.ConfigDir, "Directory containing config.json")
	dnsrouterCmd.AddCommand(dnsrouterServeCmd)
}

func runDNSRouterServe(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadFromPath(filepath.Join(dnsrouterServeConfigDir, config.ConfigFile))
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Derive routes from enabled tunnels
	var routes []dnsrouter.Route
	for _, t := range cfg.Tunnels {
		if t.IsEnabled() {
			routes = append(routes, dnsrouter.Route{
				Domain:  t.Domain,
				Backend: fmt.Sprintf("127.0.0.1:%d", t.Port),
			})
		}
	}

	// Derive default backend
	defaultBackend := ""
	if cfg.Route.Default != "" {
		if t := cfg.GetTunnelByTag(cfg.Route.Default); t != nil {
			defaultBackend = fmt.Sprintf("127.0.0.1:%d", t.Port)
		}
	}

	// Resolve listen address (0.0.0.0 → external IP)
	listenAddr := network.ResolveListenAddress(cfg.Listen.Address)

	// Create forwarder using factory
	forwarder, err := dnsrouter.NewForwarder(
		dnsrouter.ForwarderTypeNative,
		dnsrouter.ForwarderConfig{
			ListenAddr:     listenAddr,
			Routes:         routes,
			DefaultBackend: defaultBackend,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create forwarder: %w", err)
	}

	// Start forwarder
	if err := forwarder.Start(); err != nil {
		return fmt.Errorf("failed to start forwarder: %w", err)
	}

	// Wait for signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("DNS router running. Press Ctrl+C to stop.")
	<-sigCh

	log.Printf("Shutting down...")
	return forwarder.Stop()
}
