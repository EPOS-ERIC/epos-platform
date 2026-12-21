package common

import (
	"fmt"
	"net/url"
	"strings"
)

type Policies struct {
	Enabled bool           `yaml:"enabled"`
	Terms   PolicyDocument `yaml:"terms,omitempty"`
	Privacy PolicyDocument `yaml:"privacy,omitempty"`
	Cookies PolicyDocument `yaml:"cookies,omitempty"`
}

type PolicyDocument struct {
	URL         string `yaml:"url,omitempty"`
	Description string `yaml:"description,omitempty"`
}

func (p Policies) Validate() error {
	if !p.Enabled {
		return nil
	}
	for _, policy := range []struct {
		name     string
		document PolicyDocument
	}{
		{"terms", p.Terms},
		{"privacy", p.Privacy},
		{"cookies", p.Cookies},
	} {
		if strings.TrimSpace(policy.document.URL) == "" {
			return fmt.Errorf("components.orchestrator.policies.%s.url is required when policies are enabled", policy.name)
		}
		uri, err := url.Parse(policy.document.URL)
		if err != nil || uri.Scheme != "https" || uri.Hostname() == "" || uri.User != nil {
			return fmt.Errorf("components.orchestrator.policies.%s.url must be an HTTPS URL without credentials", policy.name)
		}
		if strings.TrimSpace(policy.document.Description) == "" {
			return fmt.Errorf("components.orchestrator.policies.%s.description is required when policies are enabled", policy.name)
		}
	}
	return nil
}
