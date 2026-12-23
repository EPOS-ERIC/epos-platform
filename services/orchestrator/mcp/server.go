package mcp

import (
	"context"
	"encoding/json/jsontext"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type draftEditsInput struct {
	Draft jsontext.Value `json:"draft"`
	Patch jsontext.Value `json:"patch"`
}

func NewServer() *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "EPOS Orchestrator"}, nil)

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        ProposeDraftEditsName,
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
		func(_ context.Context, _ *sdk.CallToolRequest, input draftEditsInput) (*sdk.CallToolResult, DraftProposal, error) {
			proposal, err := ProposeDraftEdits(input.Draft, input.Patch)
			if err != nil {
				return nil, DraftProposal{}, err
			}

			return nil, proposal, nil
		},
	)

	return server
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
