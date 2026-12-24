package handlers

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/chat"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
	"github.com/google/uuid"
)

func (h *ogenHandler) ResourceChat(ctx context.Context, req *orchestratorapi.ResourceChatRequest) (orchestratorapi.ResourceChatRes, error) {
	if h.chat == nil {
		return nil, apperror.New(apperror.CodeUpstreamUnavailable, "Resource chat is disabled.")
	}

	user, ok := authcontext.UserFromContext(ctx)
	if !ok || user.ID == "" {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}

	isDraft := req.Context.Type == orchestratorapi.ResourceChatDraftContextResourceChatContext
	draft := req.Context.ResourceChatDraftContext
	version := req.Context.ResourceChatVersionContext.Version
	var resourceType domain.ResourceType
	var resourceID, versionID uuid.UUID
	switch req.Context.Type {
	case orchestratorapi.ResourceChatDraftContextResourceChatContext:
		resourceType = domain.ResourceType(draft.Draft.Type)
		resourceID, versionID = draft.ResourceID, draft.VersionID
	case orchestratorapi.ResourceChatVersionContextResourceChatContext:
		resourceType = domain.ResourceType(version.Metadata.Type)
		resourceID, versionID = version.ResourceID, version.ID
	default:
		return nil, apperror.Field("context.kind", "Expected draft or version context.", nil)
	}

	stored, _, err := h.scientificMetadataClient.GetResourceVersion(ctx, user.ID, resourceType, resourceID, versionID)
	if err != nil {
		return nil, fmt.Errorf("resolve chat resource group: %w", err)
	}

	groupID, err := parseUUID("resource_version.group_id", stored.GetResource().GetGroupId())
	if err != nil {
		return nil, fmt.Errorf("resolve chat resource group: %w", err)
	}

	chatContext := chat.ResourceChatContext{
		UserGivenName:  user.GivenName,
		UserFamilyName: user.FamilyName,
		UserEmail:      user.Email,
		GroupID:        groupID.String(),
		GroupName:      stored.GetResource().GetGroupName(),
	}

	history := make([]chat.Message, 0, len(req.History))
	for _, turn := range req.History {
		history = append(history, chat.Message{Role: string(turn.Role), Content: turn.Content})
	}

	var result chat.Result
	if isDraft {
		snapshot, encodeErr := draft.Draft.MarshalJSON()
		if encodeErr != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat draft: %w", encodeErr))
		}

		result, err = h.chat.ChatDraft(ctx, req.Message, history, snapshot, chatContext)
	} else {
		version.GroupID = groupID
		version.GroupName = chatContext.GroupName
		snapshot, encodeErr := version.MarshalJSON()
		if encodeErr != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode chat resource version: %w", encodeErr))
		}

		result, err = h.chat.ChatVersion(ctx, req.Message, history, snapshot, chatContext)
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
