package handlers

import (
	"context"
	"fmt"
	"io"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ImportTurtleMetadata(ctx context.Context, body orchestratorapi.ImportTurtleMetadataReq) (*orchestratorapi.ImportResult, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("read import body: %w", err)
	}
	v, err := h.scientificMetadataClient.ImportTurtle(ctx, actor, data)
	if err != nil {
		return nil, fmt.Errorf("import turtle metadata: %w", err)
	}
	return toOrchestratorImportResult(v)
}
