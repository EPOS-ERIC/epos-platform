package handlers

import (
	"context"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func (h *ogenHandler) GetCapabilities(context.Context) (*orchestratorapi.Capabilities, error) {
	metadataSync := orchestratorapi.CapabilitiesMetadataSync{Management: orchestratorapi.CapabilitiesMetadataSyncManagementLocal}
	if h.capabilities.MetadataSyncBaseURL != "" {
		metadataSync.Management = orchestratorapi.CapabilitiesMetadataSyncManagementRemoteSync
		metadataSync.BaseURL = orchestratorapi.NewOptString(h.capabilities.MetadataSyncBaseURL)
	}

	capabilities := &orchestratorapi.Capabilities{
		MetadataSync:   metadataSync,
		Authentication: orchestratorapi.CapabilitiesAuthentication{RootURL: h.capabilities.AuthRootURL},
		Notifications:  orchestratorapi.CapabilitiesNotifications{EmailEnabled: h.capabilities.EmailEnabled},
	}
	if policies := h.capabilities.Policies; policies.Enabled {
		capabilities.Policies = orchestratorapi.CapabilitiesPolicies{
			Enabled: true,
			Terms:   orchestratorapi.NewOptPolicyDocument(orchestratorapi.PolicyDocument(policies.Terms)),
			Privacy: orchestratorapi.NewOptPolicyDocument(orchestratorapi.PolicyDocument(policies.Privacy)),
			Cookies: orchestratorapi.NewOptPolicyDocument(orchestratorapi.PolicyDocument(policies.Cookies)),
		}
	}
	if h.capabilities.LogoURL != "" {
		branding := orchestratorapi.CapabilitiesBranding{LogoURL: h.capabilities.LogoURL}
		if h.capabilities.LogoLightURL != "" {
			branding.LogoLightURL = orchestratorapi.NewOptString(h.capabilities.LogoLightURL)
		}
		if h.capabilities.FaviconURL != "" {
			branding.FaviconURL = orchestratorapi.NewOptString(h.capabilities.FaviconURL)
		}
		capabilities.Branding = orchestratorapi.NewOptCapabilitiesBranding(branding)
	}
	if h.capabilities.IssueTrackerURL != nil && h.capabilities.IssueTrackerOpenNew != nil {
		capabilities.IssueTracker = orchestratorapi.NewOptCapabilitiesIssueTracker(orchestratorapi.CapabilitiesIssueTracker{
			URL:     *h.capabilities.IssueTrackerURL,
			OpenNew: *h.capabilities.IssueTrackerOpenNew,
		})
	}
	return capabilities, nil
}
