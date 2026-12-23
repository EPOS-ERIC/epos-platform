package chat

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/mcp"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// connectTools opens an in-memory client session with the Orchestrator MCP
// server. The caller must close the session when the chat request ends.
func (s *Service) connectTools(ctx context.Context) (*sdk.ClientSession, error) {
	serverTransport, clientTransport := sdk.NewInMemoryTransports()

	serverSession, err := s.toolServer.Connect(ctx, serverTransport, nil)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("connect in-process MCP server: %w", err))
	}

	client := sdk.NewClient(&sdk.Implementation{Name: "EPOS resource chat"}, nil)

	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", errors.Join(fmt.Errorf("connect in-process MCP client: %w", err), serverSession.Close()))
	}

	return session, nil
}

// discoverDraftTools finds propose_draft_edits in the MCP registry and adapts
// its schema for the model. The harness supplies the draft at call time.
func discoverDraftTools(ctx context.Context, session *sdk.ClientSession) ([]modelTool, error) {
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("list MCP tools: %w", err))
		}

		if tool.Name != mcp.ProposeDraftEditsName {
			continue
		}

		parameters, err := bindDraftSchema(tool.InputSchema)
		if err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("adapt %q tool schema: %w", tool.Name, err))
		}

		return []modelTool{{
			Type: "function",
			Function: toolDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  parameters,
			},
		}}, nil
	}

	return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("MCP server did not advertise %q", mcp.ProposeDraftEditsName))
}

// bindDraftSchema hides the draft argument from the model. The MCP schema is unchanged.
func bindDraftSchema(input any) (jsontext.Value, error) {
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	var schema map[string]jsontext.Value
	if err := json.Unmarshal(encoded, &schema); err != nil {
		return nil, err
	}

	var properties map[string]jsontext.Value
	if err := json.Unmarshal(schema["properties"], &properties); err != nil {
		return nil, err
	}

	var required []string
	if err := json.Unmarshal(schema["required"], &required); err != nil {
		return nil, err
	}

	if properties["draft"] == nil || properties["patch"] == nil {
		return nil, errors.New("expected draft and patch properties")
	}

	delete(properties, "draft")

	required = slices.DeleteFunc(required, func(field string) bool { return field == "draft" })

	schema["properties"], err = json.Marshal(properties)
	if err != nil {
		return nil, err
	}

	schema["required"], err = json.Marshal(required)
	if err != nil {
		return nil, err
	}

	return json.Marshal(schema)
}

// callDraftTool separates model-correctable rejections from MCP call failures.
func callDraftTool(ctx context.Context, session *sdk.ClientSession, draft jsontext.Value, calls []toolCall) (*sdk.CallToolResult, *apperror.AppError, error) {
	args, rejection := draftToolArguments(draft, calls)
	if rejection != nil {
		return nil, rejection, nil
	}

	result, err := session.CallTool(ctx, args)
	if err != nil {
		return nil, nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("call MCP draft tool: %w", err))
	}

	if result.IsError {
		return nil, toolRejection(result), nil
	}

	return result, nil, nil
}

// draftToolArguments validates the model's single proposal call and binds the
// original draft to its patch before invoking the MCP tool.
// NOTE: this assumes the only available tool is `propose_draft_edits`
func draftToolArguments(draft jsontext.Value, calls []toolCall) (*sdk.CallToolParams, *apperror.AppError) {
	if len(calls) != 1 {
		return nil, apperror.Field("tool_calls", "Send exactly one propose_draft_edits call containing all patch operations.", nil)
	}

	call := calls[0]
	if call.Type != "function" || call.Function.Name != mcp.ProposeDraftEditsName {
		return nil, apperror.Field("tool_calls[0].function.name", "The only available tool is propose_draft_edits.", nil)
	}

	if call.ID == "" {
		return nil, apperror.Field("tool_calls[0].id", "Tool call ID is required.", nil)
	}

	var args struct {
		Patch jsontext.Value `json:"patch"`
	}

	err := json.Unmarshal([]byte(call.Function.Arguments), &args, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, apperror.Field("tool_calls[0].function.arguments", "Tool arguments must be a JSON object containing only patch.", err)
	}

	return &sdk.CallToolParams{
		Name: call.Function.Name,
		Arguments: map[string]jsontext.Value{
			"draft": draft,
			"patch": args.Patch,
		},
	}, nil
}

func toolRejection(result *sdk.CallToolResult) *apperror.AppError {
	var details []string
	for _, content := range result.Content {
		if text, ok := content.(*sdk.TextContent); ok && text.Text != "" {
			details = append(details, text.Text)
		}
	}

	if len(details) == 0 {
		return apperror.Field("patch", "The tool rejected the proposed patch.", nil)
	}

	return apperror.Field("patch", strings.Join(details, "\n"), nil)
}
