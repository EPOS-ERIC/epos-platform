package clients

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) ListMonitoringDistributions(ctx context.Context, actorID string) (*scientificmetadatav1.ListMonitoringDistributionsResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.resources.ListMonitoringDistributions(ctx, &scientificmetadatav1.ListMonitoringDistributionsRequest{})
	if err != nil {
		return nil, c.wrapError(ctx, "list monitoring distributions", err)
	}

	return response, nil
}

func (c *ScientificMetadata) CreateResourceDraft(ctx context.Context, actorID string, request *scientificmetadatav1.CreateResourceRequest) (*scientificmetadatav1.CreateResourceResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.resources.CreateResource(ctx, request)
	if err != nil {
		return nil, c.wrapError(ctx, "create scientific-metadata resource", err)
	}
	return response, nil
}

// GetResourceVersion returns the unchanged response and fields needed by orchestrator orchestration.
func (c *ScientificMetadata) GetResourceVersion(ctx context.Context, actorID string, resourceType domain.ResourceType, resourceID, versionID uuid.UUID) (*scientificmetadatav1.GetResourceVersionResponse, domain.ResourceVersion, error) {
	kind, err := toProtoResourceType(resourceType)
	if err != nil {
		return nil, domain.ResourceVersion{}, err
	}

	if actorID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	}

	response, err := c.resources.GetResourceVersion(ctx, &scientificmetadatav1.GetResourceVersionRequest{
		ResourceType: kind,
		ResourceId:   resourceID.String(),
		VersionId:    versionID.String(),
	})
	if err != nil {
		return nil, domain.ResourceVersion{}, c.wrapError(ctx, "get scientific-metadata resource version", err)
	}

	result, err := fromProtoResourceVersion(response.GetResource())
	if err != nil {
		return nil, domain.ResourceVersion{}, err
	}

	return response, result, nil
}

func (c *ScientificMetadata) PrepareDistributionDownload(ctx context.Context, actorID string, distributionID uuid.UUID) (domain.DownloadTarget, error) {
	if actorID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	}

	response, err := c.resources.PrepareDistributionDownload(ctx, &scientificmetadatav1.PrepareDistributionDownloadRequest{
		DistributionId: distributionID.String(),
	})
	if err != nil {
		return domain.DownloadTarget{}, c.wrapError(ctx, "prepare distribution download", err)
	}

	return fromProtoPreparedDistributionDownload(response)
}

func (c *ScientificMetadata) DistributionFormats(ctx context.Context, actorID string, distributionID uuid.UUID) ([]string, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.resources.GetDistributionFormats(ctx, &scientificmetadatav1.GetDistributionFormatsRequest{DistributionId: distributionID.String()})
	if err != nil {
		return nil, c.wrapError(ctx, "get distribution formats", err)
	}

	return response.GetFormats(), nil
}

func (c *ScientificMetadata) CheckDistributionRead(ctx context.Context, actorID string, distributionID uuid.UUID) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	_, err := c.resources.CheckDistributionRead(ctx, &scientificmetadatav1.CheckDistributionReadRequest{DistributionId: distributionID.String()})
	if err != nil {
		return c.wrapError(ctx, "check distribution read", err)
	}

	return nil
}

func (c *ScientificMetadata) RequestConversion(ctx context.Context, actorID string, input *scientificmetadatav1.RequestDistributionConversionRequest) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	_, err := c.resources.RequestDistributionConversion(ctx, input)
	if err != nil {
		return c.wrapError(ctx, "request distribution conversion", err)
	}

	return nil
}

func (c *ScientificMetadata) PrepareDistributionAccess(ctx context.Context, actorID string, request domain.AccessRequest) (domain.PreparedRequest, error) {
	if actorID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	}

	input, err := toProtoDistributionAccess(request)
	if err != nil {
		return domain.PreparedRequest{}, err
	}
	response, err := c.resources.PrepareDistributionAccess(ctx, input)
	if err != nil {
		return domain.PreparedRequest{}, c.wrapError(ctx, "prepare distribution access", err)
	}

	return fromProtoPreparedDistributionAccess(response)
}

func (c *ScientificMetadata) ListResourceVersions(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID string) (*scientificmetadatav1.ListResourceVersionsResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.resources.ListResourceVersions(ctx, &scientificmetadatav1.ListResourceVersionsRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata resource versions", err)
	}
	return response, nil
}

func (c *ScientificMetadata) ReplaceResourceDraft(ctx context.Context, actorID, resourceID, versionID string, request *scientificmetadatav1.ReplaceResourceDraftRequest) (*scientificmetadatav1.ReplaceResourceDraftResponse, []uuid.UUID, error) {
	request.ResourceId = resourceID
	request.VersionId = versionID

	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.resources.ReplaceResourceDraft(ctx, request)
	if err != nil {
		return nil, nil, c.wrapError(ctx, "replace scientific-metadata resource draft", err)
	}

	ids, err := fromProtoDistributionIDs(response.GetRemovedDistributionIds())
	if err != nil {
		c.log.ErrorContext(ctx, "invalid lifecycle synchronization data", "resource_id", resourceID, "error", err)
	}

	return response, ids, nil
}

func (c *ScientificMetadata) DiscardResourceDraft(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) ([]uuid.UUID, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.resources.DiscardResourceDraft(ctx, &scientificmetadatav1.DiscardResourceDraftRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
		VersionId:    versionID,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "discard scientific-metadata resource draft", err)
	}

	ids, err := fromProtoDistributionIDs(response.GetRemovedDistributionIds())
	if err != nil {
		c.log.ErrorContext(ctx, "invalid lifecycle synchronization data", "resource_id", resourceID, "error", err)
	}

	return ids, nil
}

func (c *ScientificMetadata) PrepareDatasetSubmission(ctx context.Context, actorID, resourceID, versionID string) (int32, []domain.SubmissionDistribution, error) {
	response, err := c.resources.PrepareDatasetSubmission(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.PrepareDatasetSubmissionRequest{
		ResourceId: resourceID,
		VersionId:  versionID,
	})
	if err != nil {
		return 0, nil, c.wrapError(ctx, "prepare dataset submission", err)
	}

	resourceUUID, err := uuid.Parse(resourceID)
	if err != nil {
		return 0, nil, err
	}

	versionUUID, err := uuid.Parse(versionID)
	if err != nil {
		return 0, nil, err
	}

	targets := make([]domain.SubmissionDistribution, 0, len(response.GetDistributions()))
	for _, value := range response.GetDistributions() {
		id, err := uuid.Parse(value.GetDistributionId())
		if err != nil || value.GetRequest() == nil {
			return 0, nil, apperror.Default(apperror.CodeInternal)
		}

		request := value.GetRequest()
		targets = append(targets, domain.SubmissionDistribution{
			ID: id,
			Request: domain.PreparedRequest{
				ResourceID: resourceUUID,
				VersionID:  versionUUID,
				Method:     domain.HTTPMethod(request.GetMethod()),
				URL:        request.GetUrl(),
				Headers:    request.GetHeaders(),
				Body:       request.GetBody(),
			},
		})
	}

	return response.GetRevision(), targets, nil
}

func (c *ScientificMetadata) SubmitResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string, revision *int32) (*scientificmetadatav1.SubmitResourceResponse, error) {
	response, err := c.resources.SubmitResource(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.SubmitResourceRequest{
		ResourceType:   resourceType,
		ResourceId:     resourceID,
		VersionId:      versionID,
		TestedRevision: revision,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "submit scientific-metadata resource", err)
	}

	return response, nil
}

func (c *ScientificMetadata) WithdrawResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) (*scientificmetadatav1.WithdrawResourceResponse, error) {
	response, err := c.resources.WithdrawResource(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.WithdrawResourceRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
		VersionId:    versionID,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "withdraw scientific-metadata resource", err)
	}

	return response, nil
}

func (c *ScientificMetadata) RejectResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID, note string) (*scientificmetadatav1.RejectResourceResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)

	response, err := c.resources.RejectResource(ctx, &scientificmetadatav1.RejectResourceRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
		VersionId:    versionID,
		Note:         note,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "reject scientific-metadata resource", err)
	}

	return response, nil
}

func (c *ScientificMetadata) ReopenResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) (*scientificmetadatav1.ReopenResourceResponse, error) {
	response, err := c.resources.ReopenResource(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.ReopenResourceRequest{ResourceType: resourceType, ResourceId: resourceID, VersionId: versionID})
	if err != nil {
		return nil, c.wrapError(ctx, "reopen scientific-metadata resource", err)
	}

	return response, nil
}

func (c *ScientificMetadata) PublishResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) (*scientificmetadatav1.PublishResourceResponse, error) {
	response, err := c.resources.PublishResource(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.PublishResourceRequest{ResourceType: resourceType, ResourceId: resourceID, VersionId: versionID})
	if err != nil {
		return nil, c.wrapError(ctx, "publish scientific-metadata resource", err)
	}
	return response, nil
}

func (c *ScientificMetadata) UnpublishResource(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) (*scientificmetadatav1.UnpublishResourceResponse, error) {
	response, err := c.resources.UnpublishResource(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.UnpublishResourceRequest{ResourceType: resourceType, ResourceId: resourceID, VersionId: versionID})
	if err != nil {
		return nil, c.wrapError(ctx, "unpublish scientific-metadata resource", err)
	}
	return response, nil
}

func (c *ScientificMetadata) CreateResourceDraftFromPublication(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID string) (*scientificmetadatav1.DraftResourceFromPublicationResponse, map[uuid.UUID]uuid.UUID, error) {
	response, err := c.resources.DraftResourceFromPublication(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.DraftResourceFromPublicationRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
	})
	if err != nil {
		return nil, nil, c.wrapError(ctx, "create scientific-metadata draft from publication", err)
	}

	pairs, err := fromProtoDistributionPairs(response.GetCopiedDistributions())
	if err != nil {
		c.log.ErrorContext(ctx, "invalid lifecycle synchronization data", "resource_id", resourceID, "error", err)
	}

	return response, pairs, nil
}

func (c *ScientificMetadata) CreateResourceDraftFromArchive(ctx context.Context, actorID string, resourceType scientificmetadatav1.ResourceType, resourceID, versionID string) (*scientificmetadatav1.DraftResourceFromArchiveResponse, map[uuid.UUID]uuid.UUID, error) {
	response, err := c.resources.DraftResourceFromArchive(metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID), &scientificmetadatav1.DraftResourceFromArchiveRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
		VersionId:    versionID,
	})
	if err != nil {
		return nil, nil, c.wrapError(ctx, "create scientific-metadata draft from archive", err)
	}

	pairs, err := fromProtoDistributionPairs(response.GetCopiedDistributions())
	if err != nil {
		c.log.ErrorContext(ctx, "invalid lifecycle synchronization data", "resource_id", resourceID, "error", err)
	}

	return response, pairs, nil
}

func (c *ScientificMetadata) CopyResource(ctx context.Context, actorID, groupID string, resourceType scientificmetadatav1.ResourceType, resourceID string) (*scientificmetadatav1.CopyPublishedResourceResponse, map[uuid.UUID]uuid.UUID, error) {
	group, err := uuid.Parse(groupID)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid group id: %w", err)
	}

	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.resources.CopyPublishedResource(ctx, &scientificmetadatav1.CopyPublishedResourceRequest{
		ResourceType: resourceType,
		ResourceId:   resourceID,
		GroupId:      group.String(),
	})
	if err != nil {
		return nil, nil, c.wrapError(ctx, "copy scientific-metadata published resource", err)
	}

	pairs, err := fromProtoDistributionPairs(response.GetCopiedDistributions())
	if err != nil {
		c.log.ErrorContext(ctx, "invalid lifecycle synchronization data", "resource_id", resourceID, "error", err)
	}

	return response, pairs, nil
}
