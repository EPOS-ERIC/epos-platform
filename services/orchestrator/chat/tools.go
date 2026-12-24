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
	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/google/uuid"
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

// discoverTools selects the MCP tools this chat can use and hides bound arguments.
func discoverTools(ctx context.Context, session *sdk.ClientSession, editable bool) ([]modelTool, error) {
	bindings := map[string]string{mcp.ListGroupCategoriesToolName: "group_id"}
	if editable {
		bindings[mcp.ProposeDraftEditsToolName] = "draft"
	}

	tools := []modelTool{clarificationTool, inspectURLTool}
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("list MCP tools: %w", err))
		}

		boundArgument, ok := bindings[tool.Name]
		if !ok {
			continue
		}

		parameters, err := bindToolArgument(tool.InputSchema, boundArgument)
		if err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("adapt %q tool schema: %w", tool.Name, err))
		}

		tools = append(tools, modelTool{
			Type: "function",
			Function: toolDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  parameters,
			},
		})

		delete(bindings, tool.Name)
	}

	for name := range bindings {
		return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("MCP server did not advertise %q", name))
	}

	return tools, nil
}

func bindToolArgument(input any, argument string) (jsontext.Value, error) {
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

	if properties[argument] == nil {
		return nil, fmt.Errorf("missing bound property %q", argument)
	}

	delete(properties, argument)
	required = slices.DeleteFunc(required, func(field string) bool { return field == argument })

	schema["properties"], err = json.Marshal(properties)
	if err != nil {
		return nil, err
	}

	if len(required) == 0 {
		delete(schema, "required")
	} else {
		schema["required"], err = json.Marshal(required)
		if err != nil {
			return nil, err
		}
	}

	return json.Marshal(schema)
}

// callDraftTool separates model-correctable rejections from MCP call failures.
func callDraftTool(ctx context.Context, session *sdk.ClientSession, draft jsontext.Value, call toolCall) (*sdk.CallToolResult, string, error) {
	args, rejection := draftToolArguments(draft, call)
	if rejection != "" {
		return nil, rejection, nil
	}

	result, err := session.CallTool(ctx, args)
	if err != nil {
		return nil, "", apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("call MCP draft tool: %w", err))
	}

	if result.IsError {
		return nil, toolErrorText(result), nil
	}

	return result, "", nil
}

func toolErrorText(result *sdk.CallToolResult) string {
	var details []string
	for _, content := range result.Content {
		if text, ok := content.(*sdk.TextContent); ok && text.Text != "" {
			details = append(details, text.Text)
		}
	}
	if len(details) == 0 {
		return "The tool did not return a result."
	}
	return strings.Join(details, "\n")
}

func callCategoryTool(ctx context.Context, session *sdk.ClientSession, groupID string) (string, []uuid.UUID, error) {
	result, err := session.CallTool(ctx, &sdk.CallToolParams{
		Name:      mcp.ListGroupCategoriesToolName,
		Arguments: map[string]string{"group_id": groupID},
	})
	if err != nil {
		return "", nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("call MCP category tool: %w", err))
	}

	if result.IsError {
		return "Could not list categories: " + toolErrorText(result), nil, nil
	}

	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		return "", nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode MCP category tool result: %w", err))
	}

	var response struct {
		Categories []struct {
			ID uuid.UUID `json:"id"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return "", nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode MCP category tool result: %w", err))
	}

	ids := make([]uuid.UUID, 0, len(response.Categories))
	for _, category := range response.Categories {
		ids = append(ids, category.ID)
	}

	return string(data), ids, nil
}

// checkCategoryLinks checks only additions; existing links may be stale.
// The patch must already have passed the MCP draft validator.
func checkCategoryLinks(draft, patch jsontext.Value, allowed []uuid.UUID) (string, error) {
	operations, err := jsonpatch.DecodePatch(patch)
	if err != nil {
		return "", err
	}

	changed := false
	for _, operation := range operations {
		path, err := operation.Path()
		if err != nil {
			return "", err
		}

		if operation.Kind() != "test" && (path == "/metadata/categories" || strings.HasPrefix(path, "/metadata/categories/")) {
			changed = true
			break
		}
	}

	if !changed {
		return "", nil
	}

	updated, err := operations.Apply(draft)
	if err != nil {
		return "", err
	}

	type categoryLinks struct {
		Metadata struct {
			Categories []uuid.UUID `json:"categories"`
		} `json:"metadata"`
	}
	var before, after categoryLinks
	if err := json.Unmarshal(draft, &before); err != nil {
		return "", err
	}

	if err := json.Unmarshal(updated, &after); err != nil {
		return "", err
	}

	for _, id := range after.Metadata.Categories {
		if slices.Contains(before.Metadata.Categories, id) || slices.Contains(allowed, id) {
			continue
		}

		if allowed == nil {
			return "List the resource group's categories before adding a category.", nil
		}

		return "The new category is not in the resource group's category list.", nil
	}

	return "", nil
}

// draftToolArguments validates the model's single proposal call and binds the
// original draft to its patch before invoking the MCP tool.
func draftToolArguments(draft jsontext.Value, call toolCall) (*sdk.CallToolParams, string) {
	if call.Type != "function" || call.Function.Name != mcp.ProposeDraftEditsToolName {
		return nil, "the edit used the wrong tool; use propose_draft_edits for edits or ask_clarification for a question"
	}

	var args struct {
		Patch jsontext.Value `json:"patch"`
	}

	err := json.Unmarshal([]byte(call.Function.Arguments), &args, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, "the edit tool expects a JSON object containing only patch"
	}

	return &sdk.CallToolParams{
		Name: call.Function.Name,
		Arguments: map[string]jsontext.Value{
			"draft": draft,
			"patch": args.Patch,
		},
	}, ""
}
