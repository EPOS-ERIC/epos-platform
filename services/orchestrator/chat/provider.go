package chat

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
)

// TODO: if this grows then we can think about using an openai compatible client library

type modelMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitzero"`
	ToolCallID string     `json:"tool_call_id,omitzero"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	Refusal    string     `json:"refusal,omitzero"`
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type completionRequest struct {
	Model             string         `json:"model"`
	Messages          []modelMessage `json:"messages"`
	Tools             []modelTool    `json:"tools,omitempty"`
	ToolChoice        string         `json:"tool_choice,omitzero"`
	ParallelToolCalls *bool          `json:"parallel_tool_calls,omitempty"`
}

type modelTool struct {
	Type     string         `json:"type"`
	Function toolDefinition `json:"function"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  jsontext.Value `json:"parameters"`
}

func (s *Service) complete(ctx context.Context, messages []modelMessage, tools []modelTool, choice string) (modelMessage, error) {
	payload := completionRequest{
		Model:      s.model,
		Messages:   messages,
		Tools:      tools,
		ToolChoice: choice,
	}

	// we want one tool call containing the whole patch
	if len(tools) > 0 {
		payload.ParallelToolCalls = new(false)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return modelMessage{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat completion request: %w", err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(data))
	if err != nil {
		return modelMessage{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("build chat completion request: %w", err))
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return modelMessage{}, completionError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return modelMessage{}, completionError(fmt.Errorf("provider returned HTTP %d", resp.StatusCode))
	}

	var result struct {
		Choices []struct {
			FinishReason string       `json:"finish_reason"`
			Message      modelMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return modelMessage{}, completionError(fmt.Errorf("decode provider response: %w", err))
	}

	if len(result.Choices) == 0 {
		return modelMessage{}, completionError(errors.New("provider returned no reply"))
	}

	reply := result.Choices[0]
	if reply.Message.Role != "assistant" || reply.Message.Refusal != "" {
		return modelMessage{}, completionError(errors.New("provider did not return an assistant reply"))
	}

	switch reply.FinishReason {
	case "stop":
		if len(reply.Message.ToolCalls) != 0 || strings.TrimSpace(reply.Message.Content) == "" {
			return modelMessage{}, completionError(errors.New("provider returned an invalid text reply"))
		}
	case "tool_calls":
		if len(reply.Message.ToolCalls) != 1 || choice == "none" || len(tools) == 0 {
			return modelMessage{}, completionError(errors.New("provider returned an unexpected tool call"))
		}

		if reply.Message.ToolCalls[0].ID == "" {
			return modelMessage{}, completionError(errors.New("provider returned a missing tool call ID"))
		}

		call := reply.Message.ToolCalls[0]
		if call.Type != "function" || !slices.ContainsFunc(tools, func(tool modelTool) bool {
			return tool.Function.Name == call.Function.Name
		}) {
			return modelMessage{}, completionError(errors.New("provider called a tool that was not offered"))
		}
	default:
		return modelMessage{}, completionError(fmt.Errorf("provider did not complete its reply: %q", reply.FinishReason))
	}

	return reply.Message, nil
}

func completionError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, context.DeadlineExceeded):
		return apperror.Wrap(apperror.CodeUpstreamTimeout, "", err)
	default:
		return apperror.Wrap(apperror.CodeUpstreamUnavailable, "The chat provider did not return a usable reply.", err)
	}
}
