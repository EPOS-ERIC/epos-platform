// Package mcp registers Orchestrator tools for Model Context Protocol clients.
package mcp

import (
	"encoding/json"

	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/distributionaccess"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/organizations"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	ProposeDraftEditsToolName   = "propose_draft_edits"
	ListGroupCategoriesToolName = "list_group_categories"
	SearchOrganizationsToolName = "search_organizations"
	SearchContactPointsToolName = "search_contact_points"
	PrepareDistributionToolName = "prepare_distribution"
)

type Service struct {
	metadata      *clients.ScientificMetadata
	organizations *organizations.Service
	access        *distributionaccess.Service
	Server        *sdk.Server
}

func NewServer(metadata *clients.ScientificMetadata, organizationService *organizations.Service, access *distributionaccess.Service) *Service {
	server := sdk.NewServer(&sdk.Implementation{Name: "EPOS Orchestrator"}, nil)

	service := &Service{
		metadata:      metadata,
		organizations: organizationService,
		access:        access,
		Server:        server,
	}

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        ProposeDraftEditsToolName,
			Description: "Validate a proposed JSON Patch against a complete replace-resource-draft request. Returns the accepted patch without saving anything.",
			InputSchema: map[string]any{
				"type":                 "object",
				"required":             []string{"draft", "patch"},
				"additionalProperties": false,
				"properties": map[string]any{
					"draft": map[string]any{
						"type":        "object",
						"description": "Complete resource draft, including resource_type, revision and metadata.",
					},
					"patch": draftPatchSchema(),
				},
			},
			OutputSchema: map[string]any{
				"type":     "object",
				"required": []string{"patch"},
				"properties": map[string]any{
					"patch": draftPatchSchema(),
				},
			},
		},
		proposeDraftEdits,
	)

	sdk.AddTool(server, &sdk.Tool{
		Name:        ListGroupCategoriesToolName,
		Description: "List available categories in an EPOS group, or resolve existing category IDs to names. Parent IDs distinguish categories in different branches.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
	}, service.listGroupCategories)

	sdk.AddTool(server, &sdk.Tool{
		Name:        SearchOrganizationsToolName,
		Description: "Search reusable EPOS organizations by name, optionally narrowed by country code. Returns at most 25 matches.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
	}, service.searchOrganizations)

	sdk.AddTool(server, &sdk.Tool{
		Name:        SearchContactPointsToolName,
		Description: "Search reusable EPOS contact points by case-insensitive email substring. Returns at most 25 matches, with exact matches first.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
	}, service.searchContactPoints)

	sdk.AddTool(server, &sdk.Tool{
		Name:         PrepareDistributionToolName,
		Description:  "Render the provider request for a stored HTTP, DYNAMIC or WFS distribution. Uses configured defaults for omitted values. Returns method, URL, headers and body without executing the request.",
		Annotations:  &sdk.ToolAnnotations{ReadOnlyHint: true},
		InputSchema:  json.RawMessage(prepareDistributionInputSchema),
		OutputSchema: json.RawMessage(prepareDistributionOutputSchema),
	}, service.prepareDistribution)

	return service
}

func draftPatchSchema() map[string]any {
	return map[string]any{
		"type": "array",
		"items": map[string]any{
			"type":     "object",
			"required": []string{"op", "path"},
			"properties": map[string]any{
				"op":   map[string]any{"enum": []string{"add", "remove", "replace", "test"}},
				"path": map[string]any{"type": "string", "pattern": "^/metadata/"},
				"value": map[string]any{
					"description": "Required for add, replace and test.",
				},
			},
		},
	}
}
