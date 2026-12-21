package config_test

import (
	"strings"
	"testing"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"gopkg.in/yaml.v3"
)

func TestDockerMainMenu(t *testing.T) {
	cfg := newConfig(t)
	for _, test := range []struct {
		menu *common.MainMenu
		want string
	}{
		{},
		{menu: new(common.MainMenu{}), want: "main_menu: []"},
		{
			menu: new(common.MainMenu{{Name: "$Help", URL: "https://example.org/help"}}),
			want: "main_menu:\n          - name: $$Help\n            url: https://example.org/help",
		},
	} {
		cfg.Components.Orchestrator.MainMenu = test.menu
		files, err := cfg.Render()
		if err != nil {
			t.Fatal(err)
		}
		compose := files["docker-compose.yaml"]
		if test.want == "" {
			if strings.Contains(compose, "main_menu:") {
				t.Fatal("omitted menu was rendered")
			}
		} else if !strings.Contains(compose, test.want) {
			t.Errorf("missing from rendered config: %s", test.want)
		}
	}
}

func TestDockerEnvConfig_Render(t *testing.T) {
	cfg := newConfig(t)
	cfg.Images.CaddyImage = "caddy:custom"
	cfg.Components.Orchestrator.Branding.LogoURL = "https://example.org/logo.png"
	cfg.Components.Orchestrator.Policies.Enabled = true
	cfg.Components.Orchestrator.Policies.Terms.URL = "https://example.org/terms"
	cfg.Components.Orchestrator.Policies.Terms.Description = "Terms of use."
	cfg.Components.Orchestrator.Policies.Privacy.URL = "https://example.org/privacy"
	cfg.Components.Orchestrator.Policies.Privacy.Description = "How we handle personal data."
	cfg.Components.Orchestrator.Policies.Cookies.URL = "https://example.org/cookies"
	cfg.Components.Orchestrator.Policies.Cookies.Description = "Cookie policy."
	files, err := cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files[".env"], "ORCHESTRATOR_AUTH_URL='http://aai-service:8080/oauth2/userinfo'") {
		t.Error("managed AAI UserInfo URL missing")
	}
	if !strings.Contains(files[".env"], "CADDY_IMAGE='caddy:custom'") {
		t.Error("configured Caddy image missing")
	}
	if !strings.Contains(files["docker-compose.yaml"], `root_url: "http://localhost:32000/aai"`) {
		t.Error("public AAI root URL missing from Orchestrator configuration")
	}
	if !strings.Contains(files["docker-compose.yaml"], `logo_url: "https://example.org/logo.png"`) {
		t.Error("branding logo missing from Orchestrator configuration")
	}
	for _, want := range []string{"policies:\n        enabled: true", `url: "https://example.org/terms"`, `description: "How we handle personal data."`} {
		if !strings.Contains(files["docker-compose.yaml"], want) {
			t.Errorf("missing from Orchestrator configuration: %s", want)
		}
	}
	if strings.Contains(files["docker-compose.yaml"], "      metadata_sync:") {
		t.Error("disabled metadata sync rendered in orchestrator config")
	}
	for _, name := range []string{"scientific-metadata:", "data-accessor:", "converter:", "converter-db:", "converter-plugins:/data/plugins", `url: "converter:8200"`, "portal-configurator:", "scientific-metadata-db:", "orchestrator_config:"} {
		if !strings.Contains(files["docker-compose.yaml"], name) {
			t.Errorf("missing %s", name)
		}
	}
	if count := strings.Count(files["docker-compose.yaml"], "platform: linux/amd64"); count != 13 {
		t.Fatalf("got %d linux/amd64 services, want 13", count)
	}
	cfg.Components.Orchestrator.MetadataSync.Enabled = true
	cfg.Components.Orchestrator.MetadataSync.Username = "sync-user"
	cfg.Components.Orchestrator.MetadataSync.Password = "test-password"
	files, err = cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	var compose map[string]any
	if err := yaml.Unmarshal([]byte(files["docker-compose.yaml"]), &compose); err != nil {
		t.Fatalf("invalid rendered compose YAML: %v", err)
	}
	for _, want := range []string{`password_env: "METADATA_SYNC_PASSWORD"`, `cron: "*/15 * * * *"`, `username: "sync-user"`} {
		if !strings.Contains(files["docker-compose.yaml"], want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(files["docker-compose.yaml"], "test-password") || !strings.Contains(files[".env"], "METADATA_SYNC_PASSWORD='test-password'") {
		t.Error("metadata sync password not confined to environment file")
	}
	cfg.Components.ScientificMetadataDatabase.Enabled = false
	files, err = cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(files["docker-compose.yaml"], "\n  scientific-metadata-db:\n    image:") {
		t.Fatal("managed metadata database rendered when disabled")
	}
	cfg.Components.ConverterDatabase.Enabled = false
	files, err = cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(files["docker-compose.yaml"], "\n  converter-db:\n    image:") {
		t.Fatal("managed converter database rendered when disabled")
	}
}

func TestProxyRoutes(t *testing.T) {
	cfg := newConfig(t)
	data, err := cfg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Components map[string]map[string]any `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"orchestrator", "aai_service"} {
		if _, ok := config.Components[name]["port"]; ok {
			t.Errorf("%s still exports a port", name)
		}
	}
	if _, ok := config.Components["backoffice"]; ok {
		t.Error("backoffice still exports fixed configuration")
	}
	if _, ok := config.Components["platform_ui"]; ok {
		t.Error("platform UI still exports fixed configuration")
	}
	if _, ok := config.Components["otel"]["grafana_port"]; ok {
		t.Error("Grafana still exports a port")
	}
	cfg.Components.OpenTelemetry.Enabled = true
	files, err := cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	var compose struct {
		Services map[string]struct {
			Ports []string `yaml:"ports"`
		} `yaml:"services"`
		Configs map[string]struct {
			Content string `yaml:"content"`
		} `yaml:"configs"`
	}
	if err := yaml.Unmarshal([]byte(files["docker-compose.yaml"]), &compose); err != nil {
		t.Fatal(err)
	}
	for name, service := range compose.Services {
		if name == "caddy" && len(service.Ports) != 1 {
			t.Errorf("caddy must expose one port, got %v", service.Ports)
		}
		if name != "caddy" && len(service.Ports) != 0 {
			t.Errorf("%s unexpectedly exposes ports: %v", name, service.Ports)
		}
	}
	caddy := compose.Configs["caddy_config"].Content
	for _, route := range []string{"/backoffice/*", "/v1/*", "/aai/*", "/grafana/*", "/openapi.yaml"} {
		if !strings.Contains(caddy, route) {
			t.Errorf("missing proxy route %s", route)
		}
	}
	for _, block := range []string{
		"handle_path /backoffice/*",
		"rewrite * /v1/",
		"handle_path /aai/*",
	} {
		if !strings.Contains(caddy, block) {
			t.Errorf("missing proxy path handling: %s", block)
		}
	}
	urls, err := cfg.BuildEnvURLs()
	if err != nil {
		t.Fatal(err)
	}
	if urls.GUIURL != "http://localhost:32000/" ||
		urls.APIBaseURL != "http://localhost:32000/v1" ||
		urls.APIDocsURL != "http://localhost:32000/scalar/" ||
		*urls.BackofficeURL != "http://localhost:32000/backoffice/" ||
		*urls.GrafanaURL != "http://localhost:32000/grafana/" {
		t.Fatalf("unexpected URLs: %+v", urls)
	}
	cfg.Port = 32001
	urls, err = cfg.BuildEnvURLs()
	if err != nil {
		t.Fatal(err)
	}
	if urls.GUIURL != "http://localhost:32001/" || *urls.BackofficeURL != "http://localhost:32001/backoffice/" ||
		cfg.AAIAuthRootURL() != "http://localhost:32001/aai" {
		t.Fatalf("unexpected URLs with custom proxy port: %+v", urls)
	}
	files, err = cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files[".env"], "PROXY_PORT=32001") {
		t.Error("custom proxy port missing from environment")
	}
	cfg.Components.AAIService.Enabled = false
	cfg.Components.OpenTelemetry.Enabled = false
	files, err = cfg.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files["docker-compose.yaml"], "respond @aai_root 404") ||
		!strings.Contains(files["docker-compose.yaml"], "respond @grafana_root 404") {
		t.Fatal("disabled services must return 404")
	}
}
