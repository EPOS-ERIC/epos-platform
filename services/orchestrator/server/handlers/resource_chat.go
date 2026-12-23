package handlers

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/chat"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func (h *ogenHandler) ResourceChat(ctx context.Context, req *orchestratorapi.ResourceChatRequest) (orchestratorapi.ResourceChatRes, error) {
	if h.chat == nil {
		return nil, apperror.New(apperror.CodeUpstreamUnavailable, "Resource chat is disabled.")
	}

	history := make([]chat.Message, 0, len(req.History))
	for _, turn := range req.History {
		history = append(history, chat.Message{Role: string(turn.Role), Content: turn.Content})
	}

	var result chat.Result
	var err error
	switch req.Context.Type {
	case orchestratorapi.ResourceChatDraftContextResourceChatContext:
		draft, encodeErr := req.Context.ResourceChatDraftContext.Draft.MarshalJSON()
		if encodeErr != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat draft: %w", encodeErr))
		}

		result, err = h.chat.ChatDraft(ctx, req.Message, history, draft)
	case orchestratorapi.ResourceChatVersionContextResourceChatContext:
		version, encodeErr := req.Context.ResourceChatVersionContext.Version.MarshalJSON()
		if encodeErr != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat resource version: %w", encodeErr))
		}

		result, err = h.chat.ChatVersion(ctx, req.Message, history, version)
	default:
		return nil, apperror.Field("context.kind", "Expected draft or version context.", nil)
	}
	if err != nil {
		return nil, err
	}

	response := &orchestratorapi.ResourceChatResponse{Message: result.Message}
	if len(result.ClarificationOptions) > 0 {
		options := make([]orchestratorapi.ResourceChatClarificationOption, 0, len(result.ClarificationOptions))
		for _, option := range result.ClarificationOptions {
			choice := orchestratorapi.ResourceChatClarificationOption{Label: option.Label}
			if option.Description != "" {
				choice.Description.SetTo(option.Description)
			}
			if option.Recommended {
				choice.Recommended.SetTo(true)
			}
			options = append(options, choice)
		}
		response.Clarification.SetTo(orchestratorapi.ResourceChatClarification{Options: options})
	}
	if result.Patch != nil {
		if err := json.Unmarshal(result.Patch, &response.Patch); err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode chat patch: %w", err))
		}
	}

	return response, nil
}
