package config

import (
	"strings"
	"testing"
)

const (
	externalAAIAuthRootURL      = "https://auth.example.com"
	externalAAIUserinfoEndpoint = externalAAIAuthRootURL + "/oauth2/userinfo"
)

func TestConfigValidate_Requirements(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(cfg *Config)
		wantErr     bool
		errContains string
	}{
		{
			name: "branding without logo",
			mutate: func(cfg *Config) {
				cfg.Components.Orchestrator.Branding.FaviconURL = "https://example.org/icon.png"
			},
			wantErr:     true,
			errContains: "branding.logo_url",
		},
		{
			name: "invalid metadata sync cron",
			mutate: func(cfg *Config) {
				cfg.Components.Orchestrator.MetadataSync.Enabled = true
				cfg.Components.Orchestrator.MetadataSync.Username = "sync"
				cfg.Components.Orchestrator.MetadataSync.Password = "test-password"
				cfg.Components.Orchestrator.MetadataSync.Cron = "invalid"
			},
			wantErr:     true,
			errContains: "metadata_sync.cron",
		},
		{
			name: "platform ui image is required",
			mutate: func(cfg *Config) {
				cfg.Images.PlatformUIImage = ""
			},
			wantErr:     true,
			errContains: "platform ui image is required",
		},
		{
			name: "orchestrator image is required",
			mutate: func(cfg *Config) {
				cfg.Images.OrchestratorImage = ""
			},
			wantErr:     true,
			errContains: "orchestrator image is required",
		},
		{
			name: "scientific-metadata database image is required when scientific-metadata database is enabled",
			mutate: func(cfg *Config) {
				cfg.Components.ScientificMetadataDatabase.Enabled = true
				cfg.Images.ScientificMetadataDBImage = ""
			},
			wantErr:     true,
			errContains: "scientific-metadata database image is required when scientific-metadata database is enabled",
		},
		{
			name: "scientific-metadata database image not required when scientific-metadata database is disabled",
			mutate: func(cfg *Config) {
				cfg.Components.ScientificMetadataDatabase.Enabled = false
				cfg.Images.ScientificMetadataDBImage = ""
			},
			wantErr: false,
		},
		{
			name: "create namespace can be disabled",
			mutate: func(cfg *Config) {
				cfg.CreateNamespace = false
			},
			wantErr: false,
		},
		{
			name: "platform ui tls secret_name required when tls enabled",
			mutate: func(cfg *Config) {
				cfg.Components.PlatformUI.TLS.Enabled = true
			},
			wantErr:     true,
			errContains: "platform ui tls secret_name is required when tls is enabled",
		},
		{
			name: "orchestrator tls secret_name required when tls enabled",
			mutate: func(cfg *Config) {
				cfg.Components.Orchestrator.TLS.Enabled = true
			},
			wantErr:     true,
			errContains: "orchestrator tls secret_name is required when tls is enabled",
		},
		{
			name: "backoffice tls secret_name required when backoffice and tls enabled",
			mutate: func(cfg *Config) {
				cfg.Components.Backoffice.TLS.Enabled = true
				cfg.Components.Orchestrator.AAI.Enabled = true
			},
			wantErr:     true,
			errContains: "backoffice tls secret_name is required when tls is enabled",
		},
		{
			name: "aai service tls secret_name required when aai service and tls enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.TLS.Enabled = true
			},
			wantErr:     true,
			errContains: "aai service tls secret_name is required when tls is enabled",
		},
		{
			name: "aai service endpoint is required when aai is enabled and embedded aai is disabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = false
				cfg.Components.Orchestrator.AAI.ServiceEndpoint = ""
			},
			wantErr:     true,
			errContains: "aai service endpoint is required when aai is enabled and embedded aai service is disabled",
		},
		{
			name: "orchestrator endpoint does not replace service endpoint validation",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = false
				cfg.Components.Orchestrator.AAI.ServiceEndpoint = ""
				cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = externalAAIAuthRootURL
			},
			wantErr:     true,
			errContains: "aai service endpoint is required when aai is enabled and embedded aai service is disabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := GetDefaultConfig()
			tt.mutate(cfg)

			err := cfg.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Validate() error = nil, want error containing %q", tt.errContains)
				}

				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("Validate() error = %q, want substring %q", err.Error(), tt.errContains)
				}

				return
			}

			if err != nil {
				t.Fatalf("Validate() error = %v, want nil", err)
			}
		})
	}
}

func TestConfigValidate_DefaultConfigIsValid(t *testing.T) {
	cfg := GetDefaultConfig()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestConfigValidate_ImagePullPolicy(t *testing.T) {
	tests := []struct {
		name        string
		policy      string
		wantPolicy  string
		wantErrText string
	}{
		{name: "default", policy: "", wantPolicy: "IfNotPresent"},
		{name: "always", policy: "Always", wantPolicy: "Always"},
		{name: "never", policy: "Never", wantPolicy: "Never"},
		{name: "invalid", policy: "Sometimes", wantErrText: "image_pull_policy must be"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := GetDefaultConfig()
			cfg.ImagePullPolicy = tt.policy

			err := cfg.Validate()
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("Validate() error = %v, want substring %q", err, tt.wantErrText)
				}
				return
			}

			if err != nil {
				t.Fatalf("Validate() error = %v, want nil", err)
			}
			if cfg.ImagePullPolicy != tt.wantPolicy {
				t.Fatalf("ImagePullPolicy = %q, want %q", cfg.ImagePullPolicy, tt.wantPolicy)
			}
		})
	}
}

func TestConfigValidate_DefaultCreateNamespaceEnabled(t *testing.T) {
	cfg := GetDefaultConfig()

	if !cfg.CreateNamespace {
		t.Fatal("GetDefaultConfig().CreateNamespace = false, want true")
	}
}

func TestConfigValidate_DefaultCertManagerIssuerConfigured(t *testing.T) {
	cfg := GetDefaultConfig()

	if cfg.CertManagerIssuer == "" {
		t.Fatal("GetDefaultConfig().CertManagerIssuer = empty, want non-empty")
	}
}

func TestConfigValidate_AAI(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(cfg *Config)
		errContains string
	}{
		{
			name: "aai service requires orchestrator aai",
			mutate: func(cfg *Config) {
				cfg.Components.AAIService.Enabled = true
				cfg.Components.Orchestrator.AAI.Enabled = false
			},
			errContains: "orchestrator aai must be enabled",
		},
		{
			name: "aai service name is required when enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.Name = ""
			},
			errContains: "aai service name is required when aai service is enabled",
		},
		{
			name: "aai service surname is required when enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.Surname = ""
			},
			errContains: "aai service surname is required when aai service is enabled",
		},
		{
			name: "aai service email is required when enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.Email = ""
			},
			errContains: "aai service email is required when aai service is enabled",
		},
		{
			name: "aai service password is required when enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.Password = ""
			},
			errContains: "aai service password is required when aai service is enabled",
		},
		{
			name: "aai service image is required when enabled",
			mutate: func(cfg *Config) {
				enableAAI(cfg)
				cfg.Components.AAIService.Enabled = true
				cfg.Images.AAIServiceImage = ""
			},
			errContains: "aai service image is required when aai service is enabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := GetDefaultConfig()
			tt.mutate(cfg)

			err := cfg.Validate()
			if err == nil {
				t.Fatalf("Validate() error = nil, want error containing %q", tt.errContains)
			}

			if !strings.Contains(err.Error(), tt.errContains) {
				t.Fatalf("Validate() error = %q, want substring %q", err.Error(), tt.errContains)
			}
		})
	}
}

func TestConfigValidate_OrchestratorAAIWithExternalEndpointIsValid(t *testing.T) {
	cfg := GetDefaultConfig()
	cfg.Components.Orchestrator.AAI.Enabled = true
	cfg.Components.Orchestrator.AAI.ServiceEndpoint = externalAAIAuthRootURL
	cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = externalAAIUserinfoEndpoint
	cfg.Components.AAIService.Enabled = false

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestConfigValidate_OrchestratorAAIWithExternalUserinfoEndpointIsValid(t *testing.T) {
	cfg := GetDefaultConfig()
	cfg.Components.Orchestrator.AAI.Enabled = true
	cfg.Components.Orchestrator.AAI.ServiceEndpoint = externalAAIUserinfoEndpoint
	cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = externalAAIUserinfoEndpoint
	cfg.Components.AAIService.Enabled = false

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestConfigValidate_OrchestratorAAIWithEmbeddedAAIAndEmptyEndpointIsValid(t *testing.T) {
	cfg := GetDefaultConfig()
	cfg.Components.Orchestrator.AAI.Enabled = true
	cfg.Components.Orchestrator.AAI.ServiceEndpoint = ""
	cfg.Components.AAIService.Enabled = true

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func enableAAI(cfg *Config) {
	cfg.Components.Orchestrator.AAI.Enabled = true
}
