package config_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigValidate(t *testing.T) {
	cfg := newConfig(t)
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, password := range []string{
		cfg.Components.ScientificMetadataDatabase.Password,
		cfg.Components.DataAccessorDatabase.Password,
		cfg.Components.ConverterDatabase.Password,
		cfg.Components.PortalConfiguratorDatabase.Password,
		cfg.Components.AAIService.Password,
		cfg.Components.OpenTelemetry.AdminPassword,
	} {
		if len(password) != 8 || strings.Trim(password, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") != "" {
			t.Fatal("generated password must contain eight alphanumeric characters")
		}
	}
	other := newConfig(t)
	if cfg.Components.ScientificMetadataDatabase.Password == other.Components.ScientificMetadataDatabase.Password {
		t.Fatal("credentials reused across new configs")
	}
	for _, tc := range []struct {
		name   string
		change func()
	}{
		{"branding without logo", func() { cfg.Components.Orchestrator.Branding.FaviconURL = "https://example.org/icon.png" }},
		{"missing name", func() { cfg.Name = "" }},
		{"missing domain", func() { cfg.Domain = "" }},
		{"invalid TLS mode", func() { cfg.TLS.Kind = "invalid" }},
		{"automatic TLS on localhost", func() { cfg.TLS.Kind = "automatic" }},
		{"automatic TLS port 80 collision", func() { cfg.TLS.Kind = "automatic"; cfg.Domain = "example.org"; cfg.ListenPort = 80 }},
		{"custom TLS missing files", func() { cfg.TLS.Kind = "custom" }},
		{"custom TLS missing key", func() { cfg.TLS.Kind = "custom"; cfg.TLS.CertFile = filepath.Join(t.TempDir(), "cert.pem") }},
		{"custom TLS relative certificate", func() {
			cfg.TLS.Kind = "custom"
			cfg.TLS.CertFile = "cert.pem"
			cfg.TLS.KeyFile = filepath.Join(t.TempDir(), "key.pem")
		}},
		{"custom TLS relative key", func() {
			cfg.TLS.Kind = "custom"
			cfg.TLS.CertFile = filepath.Join(t.TempDir(), "cert.pem")
			cfg.TLS.KeyFile = "key.pem"
		}},
		{"certificate without custom TLS", func() { cfg.TLS.CertFile = filepath.Join(t.TempDir(), "cert.pem") }},
		{"key without custom TLS", func() { cfg.TLS.Kind = "external"; cfg.TLS.KeyFile = filepath.Join(t.TempDir(), "key.pem") }},
		{"invalid listen port", func() { cfg.ListenPort = 65536 }},
		{"invalid Mailgun recipient override", func() { cfg.Components.Orchestrator.Mailgun.RecipientOverrides = []string{"invalid"} }},
		{"metadata sync missing credentials", func() { cfg.Components.Orchestrator.MetadataSync.Enabled = true }},
		{"metadata sync invalid cron", func() {
			cfg.Components.Orchestrator.MetadataSync.Enabled = true
			cfg.Components.Orchestrator.MetadataSync.Username = "sync"
			cfg.Components.Orchestrator.MetadataSync.Password = "test-password"
			cfg.Components.Orchestrator.MetadataSync.Cron = "invalid"
		}},
		{"metadata sync invalid timeout", func() {
			cfg.Components.Orchestrator.MetadataSync.Enabled = true
			cfg.Components.Orchestrator.MetadataSync.Username = "sync"
			cfg.Components.Orchestrator.MetadataSync.Password = "test-password"
			cfg.Components.Orchestrator.MetadataSync.Timeout = "0s"
		}},
		{"invalid domain", func() { cfg.Domain = "host/path" }},
		{"missing database password", func() { cfg.Components.ScientificMetadataDatabase.Password = "" }},
		{"missing retriever password", func() { cfg.Components.DataAccessorDatabase.Password = "" }},
		{"missing converter password", func() { cfg.Components.ConverterDatabase.Password = "" }},
		{"missing converter image", func() { cfg.Images.ConverterImage = "" }},
		{"missing portal-configurator password", func() { cfg.Components.PortalConfiguratorDatabase.Password = "" }},
		{"missing AAI password", func() { cfg.Components.AAIService.Password = "" }},
		{"missing orchestrator image", func() { cfg.Images.OrchestratorImage = "" }},
		{"missing caddy image", func() { cfg.Images.CaddyImage = "" }},
		{"invalid proxy port", func() { cfg.Port = 65536 }},
		{"invalid orchestrator path", func() { cfg.Components.Orchestrator.BaseURL = "/api/v1" }},
		{"invalid external database", func() {
			cfg.Components.PortalConfiguratorDatabase.Enabled = false
			cfg.Components.PortalConfiguratorDatabase.Host = ""
		}},
		{"invalid AAI URL", func() {
			cfg.Components.AAIService.Enabled = false
			cfg.Components.Orchestrator.AAI.ServiceEndpoint = "https://auth.example.org"
			cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = "invalid"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg = newConfig(t)
			tc.change()
			if err := cfg.Validate(); err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}
