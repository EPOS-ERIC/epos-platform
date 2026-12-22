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
	PoweredBy           *PoweredBy
	Policies            Policies
	MainMenu            []MenuItem
}

type PoweredBy struct {
	Text string
	URL  url.URL
}

type MenuItem struct {
	Name     string
	Icon     string
	URL      string
	Action   string
	Children []MenuItem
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
