package config_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"github.com/EPOS-ERIC/epos-platform/cli/pkg/k8s/config"
)

const (
	externalAAIAuthRootURL          = "https://auth.example.com"
	externalAAIUserinfoEndpoint     = externalAAIAuthRootURL + "/oauth2/userinfo"
	orchestratorAAIUserinfoEndpoint = "https://orchestrator-auth.example.com/oauth2/userinfo"
	orchestratorAAIKeycloakUserinfo = "https://login.envri.eu/auth/realms/envri/protocol/openid-connect/userinfo"
	dataportalTLSSecret             = "dataportal-tls"
	orchestratorTLSSecret           = "orchestrator-tls"
	certManagerIssuerAnnotation     = `cert-manager.io/cluster-issuer: "letsencrypt"`
)

func TestConfigRender(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(cfg *config.Config)
		wantFiles    []string
		wantContains map[string][]string
		notContains  map[string][]string
	}{
		{
			name: "custom main menu",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-menu"
				cfg.Components.Orchestrator.MainMenu = new(common.MainMenu{{Name: "API docs", URL: "scalar/"}})
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {"main_menu:\n    - name: API docs\n      url: scalar/"},
			},
		},
		{
			name: "hidden main menu",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-hidden-menu"
				cfg.Components.Orchestrator.MainMenu = new(common.MainMenu{})
			},
			wantContains: map[string][]string{"templates/orchestrator.yaml": {"main_menu: []"}},
		},
		{
			name: "branding",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-branding"
				cfg.Components.Orchestrator.Branding.LogoURL = "https://example.org/logo.png"
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {`logo_url: "https://example.org/logo.png"`},
			},
		},
		{
			name: "custom powered by footer",
			mutate: func(cfg *config.Config) {
				cfg.Components.Orchestrator.PoweredBy = new(common.PoweredBy{Text: "Research portal", URL: "https://example.org/research"})
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {"powered_by:\n      text: Research portal\n      url: https://example.org/research"},
			},
		},
		{
			name: "hidden powered by footer",
			mutate: func(cfg *config.Config) {
				cfg.Components.Orchestrator.PoweredBy = nil
			},
			notContains: map[string][]string{"templates/orchestrator.yaml": {"powered_by:"}},
		},
		{
			name: "policies",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-policies"
				cfg.Components.Orchestrator.Policies.Enabled = true
				cfg.Components.Orchestrator.Policies.Terms.URL = "https://example.org/terms"
				cfg.Components.Orchestrator.Policies.Terms.Description = "Terms of use."
				cfg.Components.Orchestrator.Policies.Privacy.URL = "https://example.org/privacy"
				cfg.Components.Orchestrator.Policies.Privacy.Description = "Privacy policy."
				cfg.Components.Orchestrator.Policies.Cookies.URL = "https://example.org/cookies"
				cfg.Components.Orchestrator.Policies.Cookies.Description = "How we use cookies."
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {"policies:", "enabled: true", "url: https://example.org/cookies", "description: How we use cookies."},
			},
		},
		{
			name: "metadata sync",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-sync"
				cfg.Components.Orchestrator.MetadataSync.Enabled = true
				cfg.Components.Orchestrator.MetadataSync.Username = "sync-user"
				cfg.Components.Orchestrator.MetadataSync.Password = "test-password"
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {`password_env: "METADATA_SYNC_PASSWORD"`, `cron: "*/15 * * * *"`, "name: orchestrator-metadata-sync"},
				"templates/secret.yaml":       {"name: orchestrator-metadata-sync", `password: "test-password"`},
			},
			notContains: map[string][]string{"templates/orchestrator.yaml": {"test-password"}},
		},
		{
			name: "default config renders current stack",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-default"
			},
			wantFiles: []string{
				"templates/dataportal.yaml",
				"templates/orchestrator.yaml",
				"templates/scientific-metadata.yaml",
				"templates/data-accessor.yaml",
				"templates/converter.yaml",
				"templates/portal-configurator.yaml",
			},
			wantContains: map[string][]string{
				"templates/dataportal.yaml":          {"name: dataportal", `value: "http://localhost/test-default/aai"`},
				"templates/orchestrator.yaml":        {"name: orchestrator", `url: "http://aai-service:8080/oauth2/userinfo"`, `url: "converter:8200"`, "imagePullPolicy: IfNotPresent", `nginx.ingress.kubernetes.io/proxy-body-size: "10m"`, "powered_by:\n      text: This Platform is Powered By EPOS Open Source\n      url: https://epos-eu.github.io/epos-open-source/#/"},
				"templates/scientific-metadata.yaml": {"name: scientific-metadata", "claimName: scientific-metadata-db", "kind: PersistentVolumeClaim\nmetadata:\n  name: scientific-metadata-db", "grpc:\n              port: 5000\n            timeoutSeconds: 3"},
				"templates/data-accessor.yaml":       {"name: data-accessor", "claimName: data-accessor-db", "kind: PersistentVolumeClaim\nmetadata:\n  name: data-accessor-db", "grpc:\n              port: 8100\n            timeoutSeconds: 3"},
				"templates/converter.yaml":           {"name: converter", "claimName: converter-plugins", "type: Recreate", "fsGroup: 1000", "kind: PersistentVolumeClaim\nmetadata:\n  name: converter-db", "kind: PersistentVolumeClaim\nmetadata:\n  name: converter-plugins", "grpc:\n              port: 8200\n            timeoutSeconds: 3"},
				"templates/portal-configurator.yaml": {"name: portal-configurator", "claimName: portal-configurator-db", "kind: PersistentVolumeClaim\nmetadata:\n  name: portal-configurator-db", "grpc:\n              port: 8200\n            timeoutSeconds: 3"},
			},
		},
		{
			name: "external converter database",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-external-converter-db"
				cfg.Components.ConverterDatabase.Enabled = false
				cfg.Components.ConverterDatabase.Host = "external-db"
			},
			wantContains: map[string][]string{
				"templates/converter.yaml": {`value: "external-db"`, "name: converter"},
			},
			notContains: map[string][]string{
				"templates/converter.yaml": {"claimName: converter-db", "kind: PersistentVolumeClaim\nmetadata:\n  name: converter-db"},
			},
		},
		{
			name: "image pull policy is configurable",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-image-policy"
				cfg.ImagePullPolicy = "Always"
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {"imagePullPolicy: Always"},
				"templates/converter.yaml":    {"imagePullPolicy: Always"},
			},
		},
		{
			name: "backoffice enabled renders UI",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-backoffice"
			},
			wantContains: map[string][]string{
				"templates/backoffice-ui.yaml": {"name: backoffice-ui", `value: "http://localhost/test-backoffice/aai"`},
			},
		},
		{
			name: "portal-configurator database enabled renders portal-configurator service",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-portal-configurator"
				cfg.Components.PortalConfiguratorDatabase.Enabled = true
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml":        {`url: "portal-configurator:8200"`},
				"templates/portal-configurator.yaml": {"name: portal-configurator"},
			},
		},
		{
			name: "embedded aai enabled renders manifest and orchestrator settings",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-aai"
				cfg.Components.Orchestrator.AAI.Enabled = true
				cfg.Components.AAIService.Enabled = true
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {
					`url: "http://aai-service:8080/oauth2/userinfo"`,
					`root_url: "http://localhost/test-aai/aai"`,
				},
				"templates/dataportal.yaml": {
					`value: "http://localhost/test-aai/aai"`,
				},
				"templates/aai-service.yaml": {
					"name: aai-service",
					"securityContext:\n        fsGroup: 1000",
					"kind: Ingress",
					"path: /test-aai/aai(/|$)(.*)",
					"name: INITIAL_ADMIN_NAME\n          value: \"EPOS\"",
					"name: INITIAL_ADMIN_SURNAME\n          value: \"User\"",
					"name: INITIAL_ADMIN_EMAIL\n          value: \"epos@epos.eu\"",
					"name: INITIAL_ADMIN_PASSWORD",
					"name: APP_CORS_ALLOW_ORIGIN\n          value: \"*\"",
					"name: OAUTH_GUI_URLS\n          value: \"http://localhost/test-aai/,http://localhost/test-aai/backoffice/\"",
					"kind: PersistentVolumeClaim\nmetadata:\n  name: aai\n",
				},
			},
		},
		{
			name: "embedded aai backoffice URL omits namespace when prefix is disabled",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-aai-no-prefix"
				cfg.URLPrefixNamespace = false
				cfg.Components.Orchestrator.AAI.Enabled = true
				cfg.Components.AAIService.Enabled = true
			},
			wantContains: map[string][]string{
				"templates/aai-service.yaml": {
					"name: OAUTH_GUI_URLS\n          value: \"http://localhost/,http://localhost/backoffice/\"",
				},
			},
		},
		{
			name: "embedded aai disabled supports external endpoint and auth root without manifest",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-external-aai"
				cfg.Components.Orchestrator.AAI.Enabled = true
				cfg.Components.AAIService.Enabled = false
				cfg.Components.Orchestrator.AAI.ServiceEndpoint = externalAAIUserinfoEndpoint
				cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = externalAAIUserinfoEndpoint
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {
					`url: "` + externalAAIUserinfoEndpoint + `"`,
					`root_url: "` + externalAAIAuthRootURL + `"`,
				},
				"templates/dataportal.yaml": {
					`value: "` + externalAAIAuthRootURL + `"`,
				},
			},
			notContains: map[string][]string{
				"templates/orchestrator.yaml": {"wait-for-aai-service"},
				"templates/aai-service.yaml":  {"name: aai-service", "kind: PersistentVolumeClaim"},
			},
		},
		{
			name: "orchestrator endpoint overrides orchestrator aai endpoint only",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-orchestrator-aai-endpoint"
				cfg.Components.Orchestrator.AAI.Enabled = true
				cfg.Components.AAIService.Enabled = false
				cfg.Components.Orchestrator.AAI.ServiceEndpoint = externalAAIAuthRootURL
				cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = orchestratorAAIUserinfoEndpoint + "/"
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {
					`url: "` + orchestratorAAIUserinfoEndpoint + `/"`,
				},
				"templates/dataportal.yaml": {
					`value: "` + externalAAIAuthRootURL + `"`,
				},
			},
		},
		{
			name: "orchestrator endpoint keeps existing userinfo suffix",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-orchestrator-aai-keycloak-endpoint"
				cfg.Components.Orchestrator.AAI.Enabled = true
				cfg.Components.AAIService.Enabled = false
				cfg.Components.Orchestrator.AAI.ServiceEndpoint = externalAAIAuthRootURL
				cfg.Components.Orchestrator.AAI.OrchestratorEndpoint = orchestratorAAIKeycloakUserinfo + "/"
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {
					`url: "` + orchestratorAAIKeycloakUserinfo + `/"`,
				},
				"templates/dataportal.yaml": {
					`value: "` + externalAAIAuthRootURL + `"`,
				},
			},
		},
		{
			name: "service ingress tls renders dedicated secret per ingress",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-ingress-tls"
				cfg.Components.PlatformUI.TLS.Enabled = true
				cfg.Components.PlatformUI.TLS.SecretName = dataportalTLSSecret
				cfg.Components.Orchestrator.TLS.Enabled = true
				cfg.Components.Orchestrator.TLS.SecretName = orchestratorTLSSecret
				cfg.Components.Backoffice.TLS.Enabled = true
				cfg.Components.Backoffice.TLS.SecretName = "backoffice-tls"
				cfg.Components.AAIService.Enabled = true
				cfg.Components.AAIService.TLS.Enabled = true
				cfg.Components.AAIService.TLS.SecretName = "aai-tls"
			},
			wantContains: map[string][]string{
				"templates/dataportal.yaml": {
					`secretName: "` + dataportalTLSSecret + `"`,
					certManagerIssuerAnnotation,
				},
				"templates/orchestrator.yaml": {
					`secretName: "` + orchestratorTLSSecret + `"`,
					certManagerIssuerAnnotation,
				},
				"templates/backoffice-ui.yaml": {
					`secretName: "backoffice-tls"`,
					certManagerIssuerAnnotation,
				},
				"templates/aai-service.yaml": {
					`secretName: "aai-tls"`,
					certManagerIssuerAnnotation,
				},
			},
			notContains: map[string][]string{
				"templates/dataportal.yaml":    {orchestratorTLSSecret, "backoffice-tls", "aai-tls"},
				"templates/orchestrator.yaml":  {dataportalTLSSecret, "backoffice-tls", "aai-tls"},
				"templates/backoffice-ui.yaml": {dataportalTLSSecret, orchestratorTLSSecret, "aai-tls"},
				"templates/aai-service.yaml":   {dataportalTLSSecret, orchestratorTLSSecret, "backoffice-tls"},
			},
		},
		{
			name: "service ingress tls disabled omits ingress tls block",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-ingress-tls-toggle"
				cfg.Components.PlatformUI.TLS.Enabled = true
				cfg.Components.PlatformUI.TLS.SecretName = dataportalTLSSecret
				cfg.Components.Orchestrator.TLS.Enabled = false
				cfg.Components.Orchestrator.TLS.SecretName = orchestratorTLSSecret
			},
			wantContains: map[string][]string{
				"templates/dataportal.yaml": {
					`secretName: "` + dataportalTLSSecret + `"`,
					certManagerIssuerAnnotation,
				},
			},
			notContains: map[string][]string{
				"templates/orchestrator.yaml": {"secretName:", "cert-manager.io/cluster-issuer:"},
			},
		},
		{
			name: "orchestrator cert manager annotation does not depend on aai tls",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-orchestrator-cert-issuer"
				cfg.Components.Orchestrator.TLS.Enabled = true
				cfg.Components.Orchestrator.TLS.SecretName = orchestratorTLSSecret
				cfg.Components.AAIService.TLS.Enabled = false
			},
			wantContains: map[string][]string{
				"templates/orchestrator.yaml": {
					`secretName: "` + orchestratorTLSSecret + `"`,
					certManagerIssuerAnnotation,
				},
			},
		},
		{
			name: "cert manager annotation omitted when issuer is empty",
			mutate: func(cfg *config.Config) {
				cfg.Name = "test-empty-cert-issuer"
				cfg.CertManagerIssuer = ""
				cfg.Components.PlatformUI.TLS.Enabled = true
				cfg.Components.PlatformUI.TLS.SecretName = dataportalTLSSecret
			},
			wantContains: map[string][]string{
				"templates/dataportal.yaml": {`secretName: "` + dataportalTLSSecret + `"`},
			},
			notContains: map[string][]string{
				"templates/dataportal.yaml": {"cert-manager.io/cluster-issuer:"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.GetDefaultConfig()
			if tt.mutate != nil {
				tt.mutate(cfg)
			}

			files, err := cfg.Render()
			if err != nil {
				t.Fatalf("Render() returned error: %v", err)
			}

			for _, suffix := range tt.wantFiles {
				mustGetRenderedFileBySuffix(t, files, suffix)
			}

			for suffix, substrings := range tt.wantContains {
				content := mustGetRenderedFileBySuffix(t, files, suffix)
				contentContains(t, content, suffix, substrings)
			}

			for suffix, substrings := range tt.notContains {
				content, _ := getRenderedFileBySuffix(files, suffix)
				contentExcludes(t, content, suffix, substrings)
			}
		})
	}
}

func TestIngressHost(t *testing.T) {
	for _, tc := range []struct {
		name string
		host *string
		want string
	}{
		{name: "default", want: `host: "localhost"`},
		{name: "any host", host: new(string)},
		{name: "custom", host: func() *string { s := "ingress.example.org"; return &s }(), want: `host: "ingress.example.org"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.GetDefaultConfig()
			cfg.Name = "test-ingress"
			cfg.IngressHost = tc.host
			cfg.Components.AAIService.Enabled = true
			cfg.Components.OpenTelemetry.Enabled = true
			files, err := cfg.Render()
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"orchestrator", "dataportal", "backoffice-ui", "aai-service", "otel"} {
				content := files["epos/templates/"+name+".yaml"]
				if content == "" {
					t.Fatalf("missing template %s", name)
				}
				if tc.want == "" && strings.Contains(content, "host:") {
					t.Errorf("%s contains ingress host", name)
				} else if tc.want != "" && !strings.Contains(content, tc.want) {
					t.Errorf("%s missing %s", name, tc.want)
				}
			}
			if !strings.Contains(files["epos/templates/aai-service.yaml"], "http://localhost/test-ingress/aai") {
				t.Error("public AAI URL changed")
			}
		})
	}
}

func TestIngressHostCertManagerValidation(t *testing.T) {
	cfg := config.GetDefaultConfig()
	cfg.Name = "test-ingress"
	cfg.Protocol = "https"
	cfg.Components.Orchestrator.TLS.Enabled = true
	cfg.Components.Orchestrator.TLS.SecretName = "orchestrator-tls"
	host := "other.example.org"
	cfg.IngressHost = &host
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "ingress_host must match domain") {
		t.Fatalf("unexpected validation error: %v", err)
	}
	host = ""
	if err := cfg.Validate(); err != nil {
		t.Fatalf("hostless ingress validation: %v", err)
	}
}

func mustGetRenderedFileBySuffix(t *testing.T, files map[string]string, suffix string) string {
	t.Helper()

	content, ok := getRenderedFileBySuffix(files, suffix)
	if ok {
		return content
	}

	keys := make([]string, 0, len(files))
	for path := range files {
		keys = append(keys, path)
	}
	sort.Strings(keys)

	t.Fatalf("rendered file with suffix %q not found; got files: %v", suffix, keys)

	return ""
}

func getRenderedFileBySuffix(files map[string]string, suffix string) (string, bool) {
	for path, content := range files {
		if strings.HasSuffix(path, suffix) {
			return content, true
		}
	}

	return "", false
}

func contentContains(t *testing.T, content, fileName string, expected []string) {
	t.Helper()

	for _, s := range expected {
		if !strings.Contains(content, s) {
			t.Errorf("file %q missing expected content %q", fileName, s)
		}
	}
}

func contentExcludes(t *testing.T, content, fileName string, unexpected []string) {
	t.Helper()

	for _, s := range unexpected {
		if strings.Contains(content, s) {
			t.Errorf("file %q should not contain %q", fileName, s)
		}
	}
}
