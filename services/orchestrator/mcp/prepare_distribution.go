package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/distributionapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/ogenvalidation"
	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const prepareDistributionInputSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["distribution_id", "request"],
  "properties": {
    "distribution_id": {"type": "string", "format": "uuid", "description": "ID of the stored distribution."},
    "request": {
      "type": "object",
      "additionalProperties": false,
      "required": ["type", "parameters"],
      "properties": {
        "type": {"enum": ["HTTP", "DYNAMIC", "WFS"]},
        "parameters": {
          "type": "array",
          "description": "Overrides by parameter ID for parameters without a configured role. Send [] to use defaults.",
          "items": {
            "type": "object",
            "additionalProperties": false,
            "required": ["id", "value"],
            "properties": {
              "id": {"type": "string", "format": "uuid"},
              "value": {
                "oneOf": [
                  {"type": ["string", "boolean", "number"]},
                  {"type": "array", "minItems": 1, "items": {"type": ["string", "boolean", "number"]}}
                ]
              }
            }
          }
        },
        "output_format": {"type": "string", "minLength": 1, "description": "Exact native format selector."},
        "bbox": {"type": "array", "minItems": 4, "maxItems": 4, "items": {"type": "number"}, "description": "Bounds as [west, south, east, north]."},
        "temporal_range": {
          "type": "object",
          "additionalProperties": false,
          "required": ["start", "end"],
          "properties": {
            "start": {"type": "string", "format": "date-time"},
            "end": {"type": "string", "format": "date-time"}
          }
        },
        "longitude": {"type": "number", "description": "Required for DYNAMIC requests only."},
        "latitude": {"type": "number", "description": "Required for DYNAMIC requests only."},
        "feature_type": {"type": "string", "description": "Optional feature type for WFS requests only."}
      },
      "if": {"properties": {"type": {"const": "DYNAMIC"}}},
      "then": {"required": ["longitude", "latitude"], "not": {"required": ["feature_type"]}},
      "else": {"not": {"anyOf": [{"required": ["longitude"]}, {"required": ["latitude"]}]}},
      "allOf": [
        {"if": {"required": ["feature_type"]}, "then": {"properties": {"type": {"const": "WFS"}}}}
      ]
    }
  }
}`

const prepareDistributionOutputSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["method", "url", "headers", "body"],
  "properties": {
    "method": {"enum": ["GET", "POST", "PUT", "DELETE"]},
    "url": {"type": "string", "format": "uri", "description": "Fully encoded provider URL."},
    "headers": {"type": "object", "additionalProperties": {"type": "string"}},
    "body": {"type": ["string", "null"], "description": "Rendered body as text, or null when absent."}
  }
}`

type prepareDistributionInput struct {
	DistributionID string         `json:"distribution_id"`
	Request        jsontext.Value `json:"request"`
}

func (t Service) prepareDistribution(ctx context.Context, _ *sdk.CallToolRequest, input prepareDistributionInput) (*sdk.CallToolResult, *orchestratorapi.PreparedDistributionRequest, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, nil, apperror.Default(apperror.CodeUnauthenticated)
	}

	distributionID, err := uuid.Parse(input.DistributionID)
	if err != nil || distributionID == uuid.Nil {
		return nil, nil, errors.New("distribution_id must be a nonzero UUID")
	}

	var request orchestratorapi.DistributionPrepareRequest
	if err := request.UnmarshalJSON(input.Request); err != nil {
		return nil, nil, fmt.Errorf("invalid prepare request: %w", err)
	}
	if err := request.Validate(); err != nil {
		target, cause := ogenvalidation.Leaf(err, "request")
		return nil, nil, fmt.Errorf("%s: %s", target, ogenvalidation.Detail(cause))
	}

	access, err := distributionapi.FromAPIDistributionPrepare(request, distributionID)
	if err != nil {
		return nil, nil, lookupError(err)
	}
	prepared, err := t.access.Prepare(ctx, actor, access)
	if err != nil {
		if appErr, ok := errors.AsType[*apperror.AppError](err); ok && appErr.Target != "" {
			return nil, nil, fmt.Errorf("%s: %s", appErr.Target, appErr.Detail)
		}
		return nil, nil, lookupError(err)
	}

	result, err := distributionapi.ToAPIPreparedDistributionRequest(prepared)
	if err != nil {
		return nil, nil, err
	}
	return nil, &result, nil
}
