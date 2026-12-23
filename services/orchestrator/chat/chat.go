package chat

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/mcp"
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

func NewService(baseURL, model, apiKey string, timeout time.Duration, toolServer *sdk.Server) (*Service, error) {
	if toolServer == nil {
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
		toolServer: toolServer,
	}, nil
}

// ChatDraft answers questions about an unsaved draft or returns a proposed patch.
// The MCP tool validates edits against the supplied draft, with one retry for a
// rejected proposal. ChatDraft never modifies or saves the draft.
func (s *Service) ChatDraft(ctx context.Context, message string, history []Message, draft jsontext.Value) (Result, error) {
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

	messages, err := conversation(prompt, message, history, draft)
	if err != nil {
		return Result{}, err
	}

	session, err := s.connectTools(ctx)
	if err != nil {
		return Result{}, err
	}
	defer session.Close()

	tools, err := discoverDraftTools(ctx, session)
	if err != nil {
		return Result{}, err
	}

	tools = append(tools, clarificationTool)
	const maxAttempts = 2
	toolChoice := "auto"
	var accepted *sdk.CallToolResult
	var acceptedCallID string
	var lastRejection string
	span := trace.SpanFromContext(ctx)

	for attempt := range maxAttempts {
		reply, err := s.complete(ctx, messages, tools, toolChoice)
		if err != nil {
			return Result{}, err
		}

		if len(reply.ToolCalls) == 0 {
			if attempt == 0 {
				return Result{Message: strings.TrimSpace(reply.Content)}, nil
			}

			break
		}

		call := reply.ToolCalls[0]
		if call.Function.Name == askClarification {
			return clarificationResult(call)
		}

		messages = append(messages, reply)
		result, rejection, err := callDraftTool(ctx, session, draft, call)
		if err != nil {
			return Result{}, err
		}

		if rejection == "" {
			accepted = result
			acceptedCallID = call.ID
			break
		}

		lastRejection = rejection
		span.AddEvent("chat.patch_rejected", trace.WithAttributes(
			attribute.Int("attempt", attempt+1),
			attribute.String("error.message", rejection),
		))
		if attempt == maxAttempts-1 {
			break
		}

		messages = append(messages, modelMessage{
			Role:       "tool",
			ToolCallID: call.ID,
			Content:    "Patch rejected: " + rejection,
		})

		toolChoice = "required"
	}

	if accepted == nil {
		message := "The draft is unchanged: " + lastRejection + "."
		if id := span.SpanContext().TraceID(); id.IsValid() {
			message += "\n\nTrace ID: `" + id.String() + "`"
		}

		return Result{Message: message}, nil
	}

	toolResult, err := json.Marshal(accepted.StructuredContent)
	if err != nil {
		return Result{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode MCP draft tool result: %w", err))
	}

	var proposal mcp.DraftProposal
	if err := json.Unmarshal(toolResult, &proposal); err != nil {
		return Result{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode MCP draft tool result: %w", err))
	}

	messages = append(messages, modelMessage{
		Role:       "tool",
		ToolCallID: acceptedCallID,
		Content:    string(toolResult),
	})

	return s.explainProposal(ctx, messages, tools, proposal)
}

func (s *Service) ChatVersion(ctx context.Context, message string, history []Message, version jsontext.Value) (Result, error) {
	messages, err := conversation(s.prompts.version, message, history, version)
	if err != nil {
		return Result{}, err
	}

	reply, err := s.complete(ctx, messages, []modelTool{clarificationTool}, "auto")
	if err != nil {
		return Result{}, err
	}

	if len(reply.ToolCalls) > 0 {
		return clarificationResult(reply.ToolCalls[0])
	}

	return Result{Message: strings.TrimSpace(reply.Content)}, nil
}

// conversation builds the model's messages in order: system prompt, prior turns,
// then the latest user message with the draft or stored resource version.
func conversation(prompt, message string, history []Message, resource jsontext.Value) ([]modelMessage, error) {
	if strings.TrimSpace(message) == "" {
		return nil, apperror.Field("message", "Chat message is required.", nil)
	}

	messages := make([]modelMessage, 0, len(history)+2)
	messages = append(messages, modelMessage{Role: "system", Content: prompt})
	for i, turn := range history {
		if turn.Role != "user" && turn.Role != "assistant" {
			return nil, apperror.Field(fmt.Sprintf("history[%d].role", i), "Role must be user or assistant.", nil)
		}

		messages = append(messages, modelMessage{Role: turn.Role, Content: turn.Content})
	}

	content, err := json.Marshal(map[string]any{"message": message, "resource": resource})
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat message and resource: %w", err))
	}

	return append(messages, modelMessage{Role: "user", Content: string(content)}), nil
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
