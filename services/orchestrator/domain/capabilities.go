package domain

import "net/url"

// Capabilities describes instance-wide client configuration.
type Capabilities struct {
	MetadataSyncBaseURL string
	AuthRootURL         string
	EmailEnabled        bool
	IssueTrackerURL     *url.URL
	IssueTrackerOpenNew *url.URL
	LogoURL             string
	LogoLightURL        string
	FaviconURL          string
	Policies            Policies
}

type Policies struct {
	Enabled bool
	Terms   PolicyDocument
	Privacy PolicyDocument
	Cookies PolicyDocument
}

type PolicyDocument struct {
	URL         string
	Description string
}
