package common

import (
	"fmt"
	"net/url"
	"strings"
)

type PoweredBy struct {
	Text string `yaml:"text"`
	URL  string `yaml:"url"`
}

func (p *PoweredBy) Validate() error {
	if p == nil {
		return nil
	}

	if strings.TrimSpace(p.Text) == "" {
		return fmt.Errorf("components.orchestrator.powered_by.text is required")
	}

	uri, err := url.Parse(p.URL)
	if err != nil || uri.Scheme != "https" || uri.Hostname() == "" || uri.User != nil {
		return fmt.Errorf("components.orchestrator.powered_by.url must be an HTTPS URL without credentials")
	}

	return nil
}
