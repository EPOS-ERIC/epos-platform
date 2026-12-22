package config

import (
	"fmt"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"gopkg.in/yaml.v3"
)

// EnvConfig represents the full Docker environment configuration schema.
type EnvConfig struct {
	Name       string     `yaml:"name"`
	Domain     string     `yaml:"domain"`
	TLS        TLS        `yaml:"tls"`
	Debug      bool       `yaml:"debug"`
	Port       int        `yaml:"port"`
	ListenPort int        `yaml:"listen_port"`
	Components Components `yaml:"components"`
	Images     Images     `yaml:"images"`
}

type TLSKind string

const (
	TLSDisabled  TLSKind = "disabled"
	TLSAutomatic TLSKind = "automatic"
	TLSCustom    TLSKind = "custom"
	TLSExternal  TLSKind = "external"
)

// TLS configures the public proxy's TLS mode and optional certificate files.
type TLS struct {
	Kind     TLSKind `yaml:"kind"`
	CertFile string  `yaml:"cert_file"`
	KeyFile  string  `yaml:"key_file"`
}

// Images lists the container images used by the Docker deployment.
type Images struct {
	CaddyImage                     string `yaml:"caddy"`
	PlatformUIImage                string `yaml:"platform_ui"`
	BackofficeUIImage              string `yaml:"backoffice_ui"`
	OrchestratorImage              string `yaml:"orchestrator"`
	ScientificMetadataImage        string `yaml:"scientific_metadata"`
	DataAccessorImage              string `yaml:"data_accessor"`
	ConverterImage                 string `yaml:"converter"`
	PortalConfiguratorServiceImage string `yaml:"portal_configurator_service"`
	AAIServiceImage                string `yaml:"aai_service"`
	ScientificMetadataDBImage      string `yaml:"scientific_metadata_database"`
	DataAccessorDBImage            string `yaml:"data_accessor_database"`
	ConverterDBImage               string `yaml:"converter_database"`
	PortalConfiguratorDBImage      string `yaml:"portal_configurator_database"`
	OTelLGTMImage                  string `yaml:"otel_lgtm"`
}

// UnmarshalYAML rejects obsolete image keys rather than silently dropping them.
func (i *Images) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.MappingNode {
		for n := 0; n+1 < len(node.Content); n += 2 {
			key := node.Content[n].Value
			if key == "dataportal" || key == "dataportal_image" {
				return fmt.Errorf("obsolete image key %q: use platform_ui", key)
			}
			if strings.HasSuffix(key, "_image") {
				return fmt.Errorf("obsolete image key %q: remove the _image suffix", key)
			}
		}
	}
	type images Images
	return node.Decode((*images)(i))
}

// AAI configures AAI integration for orchestrator services.
type AAI struct {
	Enabled              bool   `yaml:"enabled"`
	ServiceEndpoint      string `yaml:"service_endpoint"`
	OrchestratorEndpoint string `yaml:"orchestrator_endpoint"`
}

// Orchestrator configures orchestrator URLs and auth integrations.
type Orchestrator struct {
	AAI          AAI                 `yaml:"aai"`
	BaseURL      string              `yaml:"base_url"`
	Mailgun      Mailgun             `yaml:"mailgun"`
	MetadataSync common.MetadataSync `yaml:"metadata_sync"`
	IssueTracker common.IssueTracker `yaml:"issue_tracker"`
	Branding     common.Branding     `yaml:"branding"`
	PoweredBy    *common.PoweredBy   `yaml:"powered_by,omitempty"`
	Policies     common.Policies     `yaml:"policies"`
	MainMenu     *common.MainMenu    `yaml:"main_menu,omitempty"`
}

type Mailgun struct {
	Enable             bool     `yaml:"enable"`
	Domain             string   `yaml:"domain"`
	From               string   `yaml:"from"`
	APIKey             string   `yaml:"api_key"`
	RecipientOverrides []string `yaml:"recipient_overrides"`
}

// MetadataDatabase configures metadata database connection and pooling.
type MetadataDatabase struct {
	Enabled  bool   `yaml:"enabled"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	DBName   string `yaml:"db_name"`
}

type AAIService struct {
	Enabled  bool   `yaml:"enabled"`
	Name     string `yaml:"name"`
	Surname  string `yaml:"surname"`
	Email    string `yaml:"email"`
	Password string `yaml:"password"`
}

// OpenTelemetry configures telemetry export and an optional managed LGTM collector.
type OpenTelemetry struct {
	Enabled       bool   `yaml:"enabled"`
	Endpoint      string `yaml:"endpoint"`
	AdminUser     string `yaml:"admin_user"`
	AdminPassword string `yaml:"admin_password"`
}

func (o OpenTelemetry) ManagedCollectorEnabled() bool {
	return o.Enabled && o.Endpoint == ""
}

func (o OpenTelemetry) ExporterEndpoint() string {
	if !o.Enabled {
		return ""
	}
	if o.Endpoint != "" {
		return o.Endpoint
	}
	return "http://otel-lgtm:4318"
}

// Components groups all service-level component settings.
type Components struct {
	Orchestrator               Orchestrator     `yaml:"orchestrator"`
	ScientificMetadataDatabase MetadataDatabase `yaml:"scientific_metadata_database"`
	DataAccessorDatabase       MetadataDatabase `yaml:"data_accessor_database"`
	ConverterDatabase          MetadataDatabase `yaml:"converter_database"`
	PortalConfiguratorDatabase MetadataDatabase `yaml:"portal_configurator_database"`
	AAIService                 AAIService       `yaml:"aai_service"`
	OpenTelemetry              OpenTelemetry    `yaml:"otel"`
}

// ActiveImages returns the ordered list of configured images required by enabled services.
func (e *EnvConfig) ActiveImages() []common.NamedImage {
	images := []common.NamedImage{
		{Name: "Caddy", Ref: e.Images.CaddyImage},
		{Name: "Platform UI", Ref: e.Images.PlatformUIImage},
		{Name: "Backoffice UI", Ref: e.Images.BackofficeUIImage},
		{Name: "Orchestrator", Ref: e.Images.OrchestratorImage},
		{Name: "Scientific Metadata", Ref: e.Images.ScientificMetadataImage},
		{Name: "Data Accessor", Ref: e.Images.DataAccessorImage},
		{Name: "Converter", Ref: e.Images.ConverterImage},
		{Name: "PortalConfigurator", Ref: e.Images.PortalConfiguratorServiceImage},
	}
	if e.Components.ScientificMetadataDatabase.Enabled {
		images = append(images, common.NamedImage{Name: "Scientific Metadata Database", Ref: e.Images.ScientificMetadataDBImage})
	}
	if e.Components.DataAccessorDatabase.Enabled {
		images = append(images, common.NamedImage{Name: "Data Accessor Database", Ref: e.Images.DataAccessorDBImage})
	}
	if e.Components.ConverterDatabase.Enabled {
		images = append(images, common.NamedImage{Name: "Converter Database", Ref: e.Images.ConverterDBImage})
	}
	if e.Components.PortalConfiguratorDatabase.Enabled {
		images = append(images, common.NamedImage{Name: "PortalConfigurator Database", Ref: e.Images.PortalConfiguratorDBImage})
	}

	if e.Components.AAIService.Enabled {
		images = append(images, common.NamedImage{Name: "AAI Service", Ref: e.Images.AAIServiceImage})
	}
	if e.Components.OpenTelemetry.ManagedCollectorEnabled() {
		images = append(images, common.NamedImage{Name: "OpenTelemetry LGTM", Ref: e.Images.OTelLGTMImage})
	}

	return images
}

// AAIAuthRootURL returns the externally reachable auth root URL used by UIs.
func (e *EnvConfig) AAIAuthRootURL() string {
	if !e.Components.Orchestrator.AAI.Enabled {
		return ""
	}

	endpoint := common.TrimAuthURL(e.Components.Orchestrator.AAI.ServiceEndpoint)

	if endpoint != "" {
		return endpoint
	}

	if e.Components.AAIService.Enabled {
		return e.publicBaseURL().String() + "/aai"
	}

	return ""
}

// AAIServiceEndpoint returns orchestrator-reachable AAI service endpoint.
func (e *EnvConfig) AAIServiceEndpoint() string {
	if !e.Components.Orchestrator.AAI.Enabled {
		return ""
	}

	if endpoint := strings.TrimSpace(e.Components.Orchestrator.AAI.OrchestratorEndpoint); endpoint != "" {
		return endpoint
	}

	if e.Components.AAIService.Enabled {
		return "http://aai-service:8080/oauth2/userinfo"
	}

	return ""
}
