package common

import (
	"fmt"
	"net/url"
)

// Branding configures the deployment logos exposed by the orchestrator.
type Branding struct {
	LogoURL      string `yaml:"logo_url"`
	LogoLightURL string `yaml:"logo_light_url"`
	FaviconURL   string `yaml:"favicon_url"`
}

func (b Branding) Validate() error {
	if b.LogoURL == "" && (b.LogoLightURL != "" || b.FaviconURL != "") {
		return fmt.Errorf("components.orchestrator.branding.logo_url is required when branding is configured")
	}
	for name, value := range map[string]string{
		"logo_url": b.LogoURL, "logo_light_url": b.LogoLightURL, "favicon_url": b.FaviconURL,
	} {
		if value == "" {
			continue
		}
		uri, err := url.Parse(value)
		if err != nil || uri.Scheme != "https" || uri.Host == "" || uri.User != nil {
			return fmt.Errorf("components.orchestrator.branding.%s must be an HTTPS URL without credentials", name)
		}
	}
	return nil
}
