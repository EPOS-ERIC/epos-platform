package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	jsonpatch "github.com/evanphx/json-patch/v5"
)

const ProposeDraftEditsName = "propose_draft_edits"

// DraftProposal contains the exact RFC 6902 operations that passed validation.
type DraftProposal struct {
	Patch jsontext.Value `json:"patch"`
}

type draftOperation struct {
	Op    string           `json:"op"`
	Path  jsontext.Pointer `json:"path"`
	Value jsontext.Value   `json:"value"`
}

// ProposeDraftEdits validates edits against a copy of the supplied draft.
// It does not update the draft or write to any platform service.
func ProposeDraftEdits(draft, patch jsontext.Value) (DraftProposal, error) {
	if err := validateDraft(draft); err != nil {
		return DraftProposal{}, fmt.Errorf("invalid input draft: %w", err)
	}

	var operations []draftOperation
	if err := json.Unmarshal(patch, &operations); err != nil {
		return DraftProposal{}, fmt.Errorf("decode JSON Patch: %w", err)
	}
	if operations == nil {
		return DraftProposal{}, errors.New("patch must be an array")
	}

	decoded, err := jsonpatch.DecodePatch(patch)
	if err != nil {
		return DraftProposal{}, fmt.Errorf("decode JSON Patch: %w", err)
	}

	options := jsonpatch.NewApplyOptions()
	options.SupportNegativeIndices = false

	candidate := draft
	for i, op := range operations {
		candidate, err = applyDraftOperation(candidate, op, decoded[i:i+1], options)
		if err != nil {
			return DraftProposal{}, fmt.Errorf("patch operation %d at %q: %w", i, op.Path, err)
		}
	}

	if err := validateDraft(candidate); err != nil {
		return DraftProposal{}, fmt.Errorf("invalid patched draft: %w", err)
	}

	return DraftProposal{Patch: patch.Clone()}, nil
}

func validateDraft(data jsontext.Value) error {
	if !data.IsValid() {
		return errors.New("expected valid JSON with unique object keys")
	}

	var draft orchestratorapi.ReplaceResourceDraftRequest
	if err := draft.UnmarshalJSON(data); err != nil {
		return err
	}

	// TODO: see if maybe we can do a dry request to the scientific metadata to actually try a save of the draft

	return draft.Validate()
}

func applyDraftOperation(data jsontext.Value, op draftOperation, patch jsonpatch.Patch, options *jsonpatch.ApplyOptions) (jsontext.Value, error) {
	if !op.Path.IsValid() || !strings.HasPrefix(string(op.Path), "/metadata/") {
		return nil, errors.New("path must be a JSON Pointer below /metadata")
	}

	switch op.Op {
	case "add", "replace", "test":
		if op.Value == nil {
			return nil, errors.New("value is required")
		}
	case "remove":
	default:
		return nil, fmt.Errorf("unsupported operation %q", op.Op)
	}

	return patch.ApplyWithOptions(data, options)
}
