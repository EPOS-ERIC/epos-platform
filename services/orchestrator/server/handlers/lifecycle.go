package handlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func toProtoLifecycleResourceType(value orchestratorapi.LifecycleResourceType) (scientificmetadatav1.ResourceType, error) {
	switch value {
	case orchestratorapi.LifecycleResourceTypeDataset:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_DATASET, nil
	case orchestratorapi.LifecycleResourceTypeSoftwareApplication:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION, nil
	case orchestratorapi.LifecycleResourceTypeSoftwareSourceCode:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE, nil
	default:
		return 0, fmt.Errorf("invalid lifecycle resource type %q", value)
	}
}

func (h *ogenHandler) GetResourceVersion(ctx context.Context, q orchestratorapi.GetResourceVersionParams) (*orchestratorapi.ResourceVersion, error) {
	actor, _ := authcontext.ActorID(ctx)
	v, resource, err := h.resource.GetVersion(ctx, actor, domain.ResourceType(q.ResourceType), q.ID, q.VersionId)
	if err != nil {
		return nil, fmt.Errorf("get resource version: %w", err)
	}
	r, err := toAPIResourceVersion(v.GetResource(), resource)
	if err != nil {
		return nil, fmt.Errorf("map resource version: %w", err)
	}
	return &r, nil
}

func (h *ogenHandler) ListResourceVersions(ctx context.Context, q orchestratorapi.ListResourceVersionsParams) ([]orchestratorapi.ResourceVersionSummary, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(q.ResourceType)
	if err != nil {
		return nil, err
	}

	response, err := h.scientificMetadataClient.ListResourceVersions(ctx, actor, resourceType, q.ID.String())
	if err != nil {
		return nil, fmt.Errorf("list resource versions: %w", err)
	}
	versions, err := toAPIResourceVersionSummaries(response.GetVersions())
	if err != nil {
		return nil, fmt.Errorf("map resource version summaries: %w", err)
	}
	return versions, nil
}

func toAPIWriteResult(v *scientificmetadatav1.ResourceRecord, resourceType orchestratorapi.WriteResourceType) (*orchestratorapi.WriteResult, error) {
	if v == nil {
		return nil, errors.New("resource operation returned empty response")
	}
	status, err := toAPIVersioningStatus(v.Status)
	if err != nil {
		return nil, fmt.Errorf("map versioning status: %w", err)
	}
	return &orchestratorapi.WriteResult{
		ResourceType: resourceType,
		ID:           v.ResourceId,
		Status:       status,
	}, nil
}

func (h *ogenHandler) CopyResource(ctx context.Context, p orchestratorapi.CopyResourceParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.resource.Copy(ctx, a, p.GroupId.String(), resourceType, p.ID.String())
	if err != nil {
		return nil, fmt.Errorf("copy resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) DraftFromPublication(ctx context.Context, p orchestratorapi.DraftFromPublicationParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.resource.DraftPublication(ctx, a, resourceType, p.ID.String())
	if err != nil {
		return nil, fmt.Errorf("create draft from publication: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) DraftFromArchive(ctx context.Context, p orchestratorapi.DraftFromArchiveParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.resource.DraftArchive(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("create draft from archive: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) DiscardResourceDraftVersion(ctx context.Context, p orchestratorapi.DiscardResourceDraftVersionParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return err
	}
	if err := h.resource.Discard(ctx, a, resourceType, p.ID.String(), p.VersionId.String()); err != nil {
		return fmt.Errorf("discard resource draft: %w", err)
	}
	return nil
}

func (h *ogenHandler) SubmitResourceVersion(ctx context.Context, p orchestratorapi.SubmitResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.SubmitResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("submit resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) WithdrawResourceVersion(ctx context.Context, p orchestratorapi.WithdrawResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.WithdrawResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("withdraw resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) ReopenResourceVersion(ctx context.Context, p orchestratorapi.ReopenResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.ReopenResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("reopen resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) PublishResourceVersion(ctx context.Context, p orchestratorapi.PublishResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.PublishResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("publish resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) UnpublishResourceVersion(ctx context.Context, p orchestratorapi.UnpublishResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.UnpublishResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String())
	if err != nil {
		return nil, fmt.Errorf("unpublish resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) RejectResourceVersion(ctx context.Context, q *orchestratorapi.RejectResourceRequest, p orchestratorapi.RejectResourceVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	resourceType, err := toProtoLifecycleResourceType(p.ResourceType)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.RejectResource(ctx, a, resourceType, p.ID.String(), p.VersionId.String(), q.Note)
	if err != nil {
		return nil, fmt.Errorf("reject resource: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), orchestratorapi.WriteResourceType(p.ResourceType))
}

func (h *ogenHandler) CreateResource(ctx context.Context, q orchestratorapi.CreateResourceDraftRequest, p orchestratorapi.CreateResourceParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	in, typ, err := toProtoCreateResource(p.GroupId.String(), q)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeValidationFailed, "", err)
	}
	v, err := h.scientificMetadataClient.CreateResourceDraft(ctx, a, in)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}
	if v == nil || v.Resource == nil {
		return nil, errors.New("create resource returned empty response")
	}
	status, err := toAPIVersioningStatus(v.Resource.Status)
	if err != nil {
		return nil, fmt.Errorf("map versioning status: %w", err)
	}
	return &orchestratorapi.WriteResult{
		ResourceType: typ,
		ID:           v.Resource.ResourceId,
		Status:       status,
	}, nil
}

func (h *ogenHandler) ReplaceResourceDraftVersion(ctx context.Context, q orchestratorapi.ReplaceResourceDraftRequest, p orchestratorapi.ReplaceResourceDraftVersionParams) (*orchestratorapi.WriteResult, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	typ, in, err := toProtoReplaceResourceDraft(q)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeValidationFailed, "", err)
	}
	v, err := h.resource.Replace(ctx, a, p.ID.String(), p.VersionId.String(), in)
	if err != nil {
		return nil, fmt.Errorf("replace resource draft: %w", err)
	}
	return toAPIWriteResult(v.GetResource(), typ)
}
