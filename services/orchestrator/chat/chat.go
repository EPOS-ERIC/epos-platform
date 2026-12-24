// Package chat runs Backoffice conversations and coordinates model tool calls.
package chat

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/mcp"
	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Service struct {
	endpoint   string
	model      string
	apiKey     string
	client     *http.Client
	prompts    backofficePrompts
	toolServer *sdk.Server
}

type Message struct {
	Role    string
	Content string
}

type Result struct {
	Message              string
	Patch                jsontext.Value
	ClarificationOptions []ClarificationOption
}

func NewService(baseURL, model, apiKey string, timeout time.Duration, mcpSvc *mcp.Service) (*Service, error) {
	if mcpSvc == nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", errors.New("chat requires an MCP tool server"))
	}

	prompts, err := makeBackofficePrompts()
	if err != nil {
		return nil, err
	}

	return &Service{
		endpoint: strings.TrimRight(baseURL, "/") + "/chat/completions",
		model:    model,
		apiKey:   apiKey,
		client: &http.Client{
			Transport: otelhttp.NewTransport(http.DefaultTransport),
			Timeout:   timeout,
		},
		prompts:    prompts,
		toolServer: mcpSvc.Server,
	}, nil
}

// ChatDraft answers questions about an unsaved draft or returns a proposed patch.
// The MCP tool validates edits against the supplied draft, with one retry for a
// rejected proposal. ChatDraft never modifies or saves the draft.
func (s *Service) ChatDraft(ctx context.Context, message string, history []Message, draft jsontext.Value, chatContext ResourceChatContext) (Result, error) {
	var envelope struct {
		ResourceType domain.ResourceType `json:"resource_type"`
	}

	if err := json.Unmarshal(draft, &envelope); err != nil {
		return Result{}, apperror.Field("draft", "Draft must be a JSON object with a resource type.", err)
	}

	prompt, ok := s.prompts.drafts[envelope.ResourceType]
	if !ok {
		return Result{}, apperror.Field("draft.resource_type", "Draft resource type is not supported.", nil)
	}

	messages, err := s.prompts.conversation(prompt, message, history, draft, chatContext)
	if err != nil {
		return Result{}, err
	}

	return s.runTurn(ctx, messages, draft, chatContext.GroupID)
}

func (s *Service) ChatVersion(ctx context.Context, message string, history []Message, version jsontext.Value, chatContext ResourceChatContext) (Result, error) {
	messages, err := s.prompts.conversation(s.prompts.version, message, history, version, chatContext)
	if err != nil {
		return Result{}, err
	}

	return s.runTurn(ctx, messages, nil, chatContext.GroupID)
}

// runTurn uses a nil draft for read-only chat. A lookup does not use a patch attempt.
func (s *Service) runTurn(ctx context.Context, messages []modelMessage, draft jsontext.Value, groupID string) (Result, error) {
	session, err := s.connectTools(ctx)
	if err != nil {
		return Result{}, err
	}
	defer session.Close()

	tools, err := discoverTools(ctx, session, draft != nil)
	if err != nil {
		return Result{}, err
	}

	const maxAttempts = 2
	toolChoice := "auto"
	var lastRejection string
	var allowedCategories []uuid.UUID
	span := trace.SpanFromContext(ctx)

	for attempts := 0; attempts < maxAttempts; {
		reply, err := s.complete(ctx, messages, tools, toolChoice)
		if err != nil {
			return Result{}, err
		}

		if len(reply.ToolCalls) == 0 {
			if attempts == 0 {
				return Result{Message: strings.TrimSpace(reply.Content)}, nil
			}

			break
		}

		call := reply.ToolCalls[0]
		switch call.Function.Name {
		case askClarification:
			return clarificationResult(call)
		case inspectURLToolName:
			content, err := s.callInspectURLTool(ctx, call)
			if err != nil {
				return Result{}, err
			}

			messages, tools = recordReadToolResult(messages, tools, reply, content)
			continue
		case mcp.ListGroupCategoriesToolName:
			content, ids, err := callCategoryTool(ctx, session, groupID)
			if err != nil {
				return Result{}, err
			}

			allowedCategories = ids
			messages, tools = recordReadToolResult(messages, tools, reply, content)
			continue
		}

		messages = append(messages, reply)
		result, rejection, err := callDraftTool(ctx, session, draft, call)
		if err != nil {
			return Result{}, err
		}

		if rejection == "" {
			toolResult, err := json.Marshal(result.StructuredContent)
			if err != nil {
				return Result{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode MCP draft tool result: %w", err))
			}

			var proposal mcp.DraftProposal
			if err := json.Unmarshal(toolResult, &proposal); err != nil {
				return Result{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode MCP draft tool result: %w", err))
			}

			rejection, err = checkCategoryLinks(draft, proposal.Patch, allowedCategories)
			if err != nil {
				return Result{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("check category links: %w", err))
			}

			if rejection == "" {
				messages = append(messages, modelMessage{Role: "tool", ToolCallID: call.ID, Content: string(toolResult)})
				return s.explainProposal(ctx, messages, tools, proposal)
			}
		}

		attempts++
		lastRejection = rejection
		span.AddEvent("chat.patch_rejected", trace.WithAttributes(
			attribute.Int("attempt", attempts),
			attribute.String("error.message", rejection),
		))
		if attempts == maxAttempts {
			break
		}

		messages = append(messages, modelMessage{
			Role:       "tool",
			ToolCallID: call.ID,
			Content:    "Patch rejected: " + rejection,
		})

		toolChoice = "required"
	}

	// TODO: improve this message
	message := "The draft is unchanged: " + lastRejection
	if !strings.HasSuffix(message, ".") {
		message += "."
	}
	if id := span.SpanContext().TraceID(); id.IsValid() {
		message += "\n\nTrace ID: `" + id.String() + "`"
	}

	return Result{Message: message}, nil
}

// recordReadToolResult adds the reply and result, then removes the tool for this turn.
func recordReadToolResult(messages []modelMessage, tools []modelTool, reply modelMessage, content string) ([]modelMessage, []modelTool) {
	call := reply.ToolCalls[0]

	messages = append(messages, reply, modelMessage{Role: "tool", ToolCallID: call.ID, Content: content})

	tools = slices.DeleteFunc(tools, func(tool modelTool) bool {
		return tool.Function.Name == call.Function.Name
	})

	return messages, tools
}

func (s *Service) explainProposal(ctx context.Context, messages []modelMessage, tools []modelTool, proposal mcp.DraftProposal) (Result, error) {
	reply, err := s.complete(ctx, messages, tools, "none")
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}

	if err != nil {
		return Result{
			Message: "Backoffice applies these edits to the open draft. Click **Save** to persist them.",
			Patch:   proposal.Patch,
		}, nil
	}

	return Result{Message: strings.TrimSpace(reply.Content), Patch: proposal.Patch}, nil
}
