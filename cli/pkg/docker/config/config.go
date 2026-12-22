// Package config provides Docker environment configuration loading, modeling, validation, and rendering.
package config

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"math/big"
	"net"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"github.com/EPOS-ERIC/epos-platform/cli/display"
	"gopkg.in/yaml.v3"
)

//go:embed default.yaml
var defaultConfig []byte

// GetDefaultConfig creates a default Docker configuration with unique credentials.
func GetDefaultConfig() (*EnvConfig, error) {
	var config EnvConfig
	if err := yaml.Unmarshal(defaultConfig, &config); err != nil {
		return nil, fmt.Errorf("unmarshal default config: %w", err)
	}
	for _, password := range []*string{
		&config.Components.ScientificMetadataDatabase.Password,
		&config.Components.DataAccessorDatabase.Password,
		&config.Components.ConverterDatabase.Password,
		&config.Components.PortalConfiguratorDatabase.Password,
		&config.Components.AAIService.Password,
		&config.Components.OpenTelemetry.AdminPassword,
	} {
		value, err := generatePassword()
		if err != nil {
			return nil, fmt.Errorf("generate environment password: %w", err)
		}
		*password = value
	}
	return &config, nil
}

func generatePassword() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var password [8]byte
	for i := range password {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		password[i] = alphabet[index.Int64()]
	}
	return string(password[:]), nil
}

// LoadConfig loads a Docker configuration from a YAML file.
func LoadConfig(path string) (*EnvConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %s: %w", path, err)
	}
	config, err := LoadConfigFromBytes(data)
	if err != nil {
		return nil, fmt.Errorf("parse config file %s: %w", path, err)
	}
	return config, nil
}

// LoadConfigFromBytes loads a Docker configuration from YAML bytes.
func LoadConfigFromBytes(data []byte) (*EnvConfig, error) {
	var config EnvConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("unmarshal config yaml: %w", err)
	}
	return &config, nil
}

// Bytes marshals the current configuration to YAML bytes.
func (e *EnvConfig) Bytes() ([]byte, error) {
	data, err := yaml.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}
	return data, nil
}

// Save writes the current configuration as YAML to path.
func (e *EnvConfig) Save(path string) error {
	data, err := e.Bytes()
	if err != nil {
		return err
	}
	if err := common.CreateFileWithContent(path, string(data), false); err != nil {
		return fmt.Errorf("create config file: %w", err)
	}
	return nil
}

// BuildEnvURLs builds public GUI, API, backoffice, and optional Grafana URLs.
func (e *EnvConfig) BuildEnvURLs() (*common.URLs, error) {
	buildURL := func(basePath string) (string, error) {
		return url.JoinPath(e.publicBaseURL().String(), basePath)
	}
	guiURL, err := buildURL("/")
	if err != nil {
		return nil, fmt.Errorf("build GUI URL: %w", err)
	}
	apiURL, err := buildURL(e.Components.Orchestrator.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("build API URL: %w", err)
	}
	backofficeURL, err := buildURL("/backoffice/")
	if err != nil {
		return nil, fmt.Errorf("build backoffice URL: %w", err)
	}
	docsURL, err := buildURL("/scalar/")
	if err != nil {
		return nil, fmt.Errorf("build API docs URL: %w", err)
	}
	urls := &common.URLs{GUIURL: guiURL, APIDocsURL: docsURL, APIBaseURL: apiURL, BackofficeURL: &backofficeURL}
	if e.Components.OpenTelemetry.ManagedCollectorEnabled() {
		grafanaURL, err := buildURL("/grafana/")
		if err != nil {
			return nil, fmt.Errorf("build Grafana URL: %w", err)
		}
		urls.GrafanaURL = &grafanaURL
	}
	return urls, nil
}

func (e *EnvConfig) PublicScheme() string {
	if e.TLS.Kind == TLSDisabled {
		return "http"
	}
	return "https"
}

func (e *EnvConfig) PublicPort() int {
	if e.Port != 0 {
		return e.Port
	}
	if e.TLS.Kind == TLSDisabled {
		return 80
	}
	return 443
}

func (e *EnvConfig) ProxyListenPort() int {
	if e.ListenPort != 0 {
		return e.ListenPort
	}
	return e.PublicPort()
}

func (e *EnvConfig) publicBaseURL() *url.URL {
	scheme := e.PublicScheme()
	host := e.Domain
	if (e.PublicPort() != 80 || scheme != "http") && (e.PublicPort() != 443 || scheme != "https") {
		host = net.JoinHostPort(host, strconv.Itoa(e.PublicPort()))
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}

	return &url.URL{Scheme: scheme, Host: host}
}

func (e *EnvConfig) PublicOrigin() string {
	return e.publicBaseURL().String()
}

// BackofficeURL returns the externally reachable backoffice base URL.
func (e *EnvConfig) BackofficeURL() string {
	result, err := url.JoinPath(e.publicBaseURL().String(), "/backoffice/")
	if err != nil {
		return ""
	}
	return result
}

func (e *EnvConfig) GrafanaURL() string {
	base := e.publicBaseURL()
	base.Path = "/grafana/"
	return base.String()
}

// PlatformURL returns the externally reachable platform GUI base URL.
func (e *EnvConfig) PlatformURL() string {
	result, err := url.JoinPath(e.publicBaseURL().String(), "/")
	if err != nil {
		return ""
	}
	return result
}

// CheckForUpdates checks configured container images for newer tags.
func (e *EnvConfig) CheckForUpdates() ([]display.ImageUpdateInfo, error) {
	updates, err := common.CheckImagesForUpdates(e.ActiveImages())
	if err != nil {
		return nil, fmt.Errorf("check images for updates: %w", err)
	}
	return updates, nil
}

// Validate checks whether the configuration contains all required values.
func (e *EnvConfig) Validate() error {
	if err := e.Components.Orchestrator.MainMenu.Validate(); err != nil {
		return err
	}
	if err := e.Components.Orchestrator.Branding.Validate(); err != nil {
		return err
	}
	if err := e.Components.Orchestrator.PoweredBy.Validate(); err != nil {
		return err
	}
	if err := e.Components.Orchestrator.Policies.Validate(); err != nil {
		return err
	}
	if err := e.Components.Orchestrator.IssueTracker.Validate(); err != nil {
		return err
	}
	if err := e.Components.Orchestrator.MetadataSync.Validate(); err != nil {
		return err
	}
	for i, recipient := range e.Components.Orchestrator.Mailgun.RecipientOverrides {
		address, err := mail.ParseAddress(recipient)
		if err != nil || address.Address != recipient {
			return fmt.Errorf("components.orchestrator.mailgun.recipient_overrides[%d] must be a valid email address", i)
		}
	}
	if m := e.Components.Orchestrator.Mailgun; m.Enable && (m.Domain == "" || m.From == "" || m.APIKey == "") {
		return fmt.Errorf("Mailgun domain, sender and API key are required when enabled")
	}
	if e.Name == "" || e.Domain == "" {
		return fmt.Errorf("environment name and domain are required")
	}
	if e.TLS.Kind != TLSDisabled && e.TLS.Kind != TLSAutomatic && e.TLS.Kind != TLSCustom && e.TLS.Kind != TLSExternal {
		return fmt.Errorf("tls.kind must be disabled, automatic, custom, or external")
	}
	if e.TLS.Kind == TLSCustom {
		if !filepath.IsAbs(e.TLS.CertFile) || !filepath.IsAbs(e.TLS.KeyFile) {
			return fmt.Errorf("tls.cert_file and tls.key_file must be absolute paths when tls.kind is custom")
		}
	} else if e.TLS.CertFile != "" || e.TLS.KeyFile != "" {
		return fmt.Errorf("tls.cert_file and tls.key_file require custom TLS")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9.-]+$`).MatchString(e.Domain) && net.ParseIP(e.Domain) == nil {
		return fmt.Errorf("domain must be a hostname or unbracketed IP address")
	}
	if e.TLS.Kind == TLSAutomatic && (net.ParseIP(e.Domain) != nil || !strings.Contains(e.Domain, ".") || strings.HasSuffix(strings.ToLower(e.Domain), ".localhost")) {
		return fmt.Errorf("automatic TLS requires a public domain name")
	}
	if e.Components.Orchestrator.BaseURL != "/v1" {
		return fmt.Errorf("orchestrator base_url must be /v1")
	}
	if e.Port < 0 || e.Port > 65535 || e.ListenPort < 0 || e.ListenPort > 65535 {
		return fmt.Errorf("port and listen_port must be between 0 and 65535")
	}
	if e.TLS.Kind == TLSAutomatic && (e.PublicPort() == 80 || e.ProxyListenPort() == 80) {
		return fmt.Errorf("automatic TLS port and listen_port cannot be 80, which is reserved for HTTP validation")
	}
	if !e.Components.Orchestrator.AAI.Enabled || e.AAIAuthRootURL() == "" || e.AAIServiceEndpoint() == "" {
		return fmt.Errorf("orchestrator AAI and its public and orchestrator endpoints are required")
	}
	if e.Components.AAIService.Enabled && (e.Components.Orchestrator.AAI.ServiceEndpoint != "" || e.Components.Orchestrator.AAI.OrchestratorEndpoint != "") {
		return fmt.Errorf("external AAI endpoints cannot be used with the managed AAI service")
	}
	for _, endpoint := range []string{e.AAIAuthRootURL(), e.AAIServiceEndpoint()} {
		parsed, err := url.Parse(endpoint)
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || strings.ContainsAny(endpoint, "\"\\\r\n") {
			return fmt.Errorf("AAI endpoints must be absolute HTTP(S) URLs without credentials, query or fragment")
		}
	}
	if otel := e.Components.OpenTelemetry; otel.Enabled && otel.Endpoint != "" {
		parsed, err := url.Parse(otel.Endpoint)
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || strings.ContainsAny(otel.Endpoint, "\"\\\r\n") {
			return fmt.Errorf("OpenTelemetry endpoint must be an absolute HTTP(S) URL without credentials, query or fragment")
		}
	}
	if aai := e.Components.AAIService; aai.Enabled {
		if strings.TrimSpace(aai.Name) == "" || strings.TrimSpace(aai.Surname) == "" || strings.TrimSpace(aai.Email) == "" || strings.TrimSpace(aai.Password) == "" {
			return fmt.Errorf("AAI administrator credentials are required")
		}
	}
	if otel := e.Components.OpenTelemetry; otel.ManagedCollectorEnabled() {
		if strings.TrimSpace(otel.AdminUser) == "" || strings.TrimSpace(otel.AdminPassword) == "" {
			return fmt.Errorf("grafana admin credentials are required when managed LGTM is enabled")
		}
	}
	for _, db := range []struct {
		name  string
		value MetadataDatabase
	}{
		{"scientific-metadata", e.Components.ScientificMetadataDatabase},
		{"data-accessor", e.Components.DataAccessorDatabase},
		{"converter", e.Components.ConverterDatabase},
		{"portal-configurator", e.Components.PortalConfiguratorDatabase},
	} {
		if db.value.User == "" || db.value.Password == "" || db.value.DBName == "" {
			return fmt.Errorf("%s database name, user and password are required", db.name)
		}
		if !db.value.Enabled && (db.value.Host == "" || db.value.Port < 1 || db.value.Port > 65535) {
			return fmt.Errorf("%s external database host and valid port are required", db.name)
		}
	}
	for _, image := range e.ActiveImages() {
		if strings.TrimSpace(image.Ref) == "" {
			return fmt.Errorf("%s image is required", image.Name)
		}
	}
	return nil
}
