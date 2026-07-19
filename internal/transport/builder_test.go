package transport

import (
	"testing"

	"github.com/net2share/dnstm/internal/config"
)

// A xray tunnel must never reach the backend-dependent/systemd-managed
// code paths below the early return in BuildTunnelService - passing a nil
// backend (as real callers do for this transport, see
// config.TunnelConfig.IsExternallyManaged) would otherwise panic on the
// backend.Address dereference, and calling CreateService() on the result
// must be a safe no-op rather than trying to create a systemd unit for a
// process dnstm doesn't own.
func TestBuildTunnelService_Xray(t *testing.T) {
	tunnel := &config.TunnelConfig{
		Tag:       "xdns",
		Transport: config.TransportXray,
		Domain:    "t.example.com",
		Port:      6100,
	}

	b := NewBuilder()
	result, err := b.BuildTunnelService(tunnel, nil, &BuildOptions{BindHost: "127.0.0.1", BindPort: 6100})
	if err != nil {
		t.Fatalf("BuildTunnelService() unexpected error: %v", err)
	}
	if !result.ExternallyManaged {
		t.Error("result.ExternallyManaged = false, want true for xray transport")
	}
	if result.ExecStart != "" {
		t.Errorf("result.ExecStart = %q, want empty for xray transport (nothing to spawn)", result.ExecStart)
	}
	if result.ConfigDir != "" {
		t.Errorf("result.ConfigDir = %q, want empty for xray transport (nothing to configure)", result.ConfigDir)
	}

	// CreateService must be a safe no-op, not attempt to create a systemd
	// unit (which would fail/panic outside a real systemd environment).
	if err := result.CreateService("dnstm-xdns"); err != nil {
		t.Errorf("CreateService() unexpected error: %v", err)
	}
}

func TestBuildTunnelService_UnknownTransport(t *testing.T) {
	tunnel := &config.TunnelConfig{
		Tag:       "bogus",
		Transport: "not-a-real-transport",
		Domain:    "t.example.com",
	}
	backend := &config.BackendConfig{Tag: "socks", Type: config.BackendSOCKS, Address: "127.0.0.1:1080"}

	b := NewBuilder()
	_, err := b.BuildTunnelService(tunnel, backend, &BuildOptions{BindHost: "127.0.0.1", BindPort: 5310})
	if err == nil {
		t.Fatal("BuildTunnelService() expected error for unknown transport, got nil")
	}
}
