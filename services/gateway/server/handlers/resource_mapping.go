package handlers

import (
	"errors"
	"fmt"

	metadatalifecyclev1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/metadata_lifecycle/v1"
	"github.com/EPOS-ERIC/epos-platform/services/gateway/domain"
	gatewayapi "github.com/EPOS-ERIC/epos-platform/services/gateway/gen/gatewayapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toAPIResourceVersion(v *metadatalifecyclev1.ResourceVersion, enrichment domain.ResourceVersion) (gatewayapi.ResourceVersion, error) {
	if v == nil {
		return gatewayapi.ResourceVersion{}, errors.New("decode metadata-lifecycle resource record: response is empty")
	}

	status, err := toAPIVersioningStatus(v.Status)
	if err != nil {
		return gatewayapi.ResourceVersion{}, err
	}

	resourceID, err := parseUUID("resource_version.resource_id", v.ResourceId)
	if err != nil {
		return gatewayapi.ResourceVersion{}, err
	}

	versionID, err := parseUUID("resource_version.id", v.Id)
	if err != nil {
		return gatewayapi.ResourceVersion{}, err
	}

	groupID, err := parseUUID("resource_version.group_id", v.GroupId)
	if err != nil {
		return gatewayapi.ResourceVersion{}, err
	}

	metadata, err := toAPIResourceMetadata(v)
	if err != nil {
		return gatewayapi.ResourceVersion{}, err
	}

	if metadata.IsDatasetResourceMetadata() {
		metadata.DatasetResourceMetadata = withAvailableConversions(metadata.DatasetResourceMetadata, enrichment.ConversionsByDistribution)
	}

	var rejectionNote gatewayapi.OptString
	if v.RejectionNote != nil {
		rejectionNote = gatewayapi.NewOptString(*v.RejectionNote)
	}
	rejectedBy := gatewayapi.OptString{}
	if v.RejectedBy != nil {
		rejectedBy = gatewayapi.NewOptString(*v.RejectedBy)
	}
	rejectedAt := gatewayapi.OptDateTime{}
	if v.RejectedAt != nil {
		rejectedAt = gatewayapi.NewOptDateTime(v.RejectedAt.AsTime())
	}
	return gatewayapi.ResourceVersion{
		ResourceID:    resourceID,
		ID:            versionID,
		Revision:      v.Revision,
		Status:        status,
		CreatedBy:     v.CreatedBy,
		GroupID:       groupID,
		GroupName:     v.GroupName,
		CreatedAt:     v.CreatedAt.AsTime(),
		UpdatedAt:     v.UpdatedAt.AsTime(),
		RejectedBy:    rejectedBy,
		RejectedAt:    rejectedAt,
		RejectionNote: rejectionNote,
		Metadata:      metadata,
	}, nil
}

func toAPIResourceVersionSummaries(values []*metadatalifecyclev1.ResourceVersionSummary) ([]gatewayapi.ResourceVersionSummary, error) {
	result := make([]gatewayapi.ResourceVersionSummary, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, errors.New("decode metadata-lifecycle resource version summary: response is empty")
		}
		resourceType, err := toAPIDiscoveryResourceType(value.ResourceType)
		if err != nil {
			return nil, err
		}
		status, err := toAPIVersioningStatus(value.Status)
		if err != nil {
			return nil, err
		}
		resourceID, err := parseUUID("resource_version_summary.resource_id", value.ResourceId)
		if err != nil {
			return nil, err
		}
		versionID, err := parseUUID("resource_version_summary.id", value.Id)
		if err != nil {
			return nil, err
		}

		mapped := gatewayapi.ResourceVersionSummary{
			ResourceType: resourceType,
			ResourceID:   resourceID,
			ID:           versionID,
			Revision:     value.Revision,
			Status:       status,
			Name:         value.Name,
			CreatedBy:    value.CreatedBy,
			CreatedAt:    value.CreatedAt.AsTime(),
			UpdatedAt:    value.UpdatedAt.AsTime(),
		}
		mapped.SubmittedBy = toAPIRequiredNilString(value.SubmittedBy)
		setAPINilDateTime(&mapped.SubmittedAt, value.SubmittedAt)
		mapped.PublishedBy = toAPIRequiredNilString(value.PublishedBy)
		setAPINilDateTime(&mapped.PublishedAt, value.PublishedAt)
		mapped.ArchivedBy = toAPIRequiredNilString(value.ArchivedBy)
		setAPINilDateTime(&mapped.ArchivedAt, value.ArchivedAt)
		mapped.RejectedBy = toAPIRequiredNilString(value.RejectedBy)
		setAPINilDateTime(&mapped.RejectedAt, value.RejectedAt)
		mapped.RejectionNote = toAPIRequiredNilString(value.RejectionNote)
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIDiscoveryResourceType(value metadatalifecyclev1.ResourceType) (gatewayapi.DiscoveryResourceType, error) {
	switch value {
	case metadatalifecyclev1.ResourceType_RESOURCE_TYPE_DATASET:
		return gatewayapi.DiscoveryResourceTypeDataset, nil
	case metadatalifecyclev1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION:
		return gatewayapi.DiscoveryResourceTypeSoftwareApplication, nil
	case metadatalifecyclev1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE:
		return gatewayapi.DiscoveryResourceTypeSoftwareSourceCode, nil
	default:
		return "", errors.New("unknown resource type")
	}
}

func setAPINilDateTime(out *gatewayapi.NilDateTime, value *timestamppb.Timestamp) {
	if value == nil {
		out.SetToNull()
		return
	}
	out.SetTo(value.AsTime())
}

func toAPIVersioningStatus(status metadatalifecyclev1.VersioningStatus) (gatewayapi.VersioningStatus, error) {
	switch status {
	case metadatalifecyclev1.VersioningStatus_VERSIONING_STATUS_PUBLISHED:
		return gatewayapi.VersioningStatusPUBLISHED, nil
	case metadatalifecyclev1.VersioningStatus_VERSIONING_STATUS_DRAFT:
		return gatewayapi.VersioningStatusDRAFT, nil
	case metadatalifecyclev1.VersioningStatus_VERSIONING_STATUS_SUBMITTED:
		return gatewayapi.VersioningStatusSUBMITTED, nil
	case metadatalifecyclev1.VersioningStatus_VERSIONING_STATUS_ARCHIVED:
		return gatewayapi.VersioningStatusARCHIVED, nil
	case metadatalifecyclev1.VersioningStatus_VERSIONING_STATUS_REJECTED:
		return gatewayapi.VersioningStatusREJECTED, nil
	default:
		return "", errors.New("unknown versioning status")
	}
}

func toAPIResourceMetadata(v *metadatalifecyclev1.ResourceVersion) (gatewayapi.ResourceVersionMetadata, error) {
	switch {
	case v.GetDataset() != nil:
		metadata, err := toAPIDatasetMetadata(v.GetDataset())
		if err != nil {
			return gatewayapi.ResourceVersionMetadata{}, err
		}
		return gatewayapi.NewDatasetResourceMetadataResourceVersionMetadata(metadata), nil
	case v.GetSoftwareApplication() != nil:
		metadata, mapErr := toAPISoftwareApplicationMetadata(v.GetSoftwareApplication())
		if mapErr != nil {
			return gatewayapi.ResourceVersionMetadata{}, mapErr
		}
		return gatewayapi.NewSoftwareApplicationResourceMetadataResourceVersionMetadata(metadata), nil
	case v.GetSoftwareSourceCode() != nil:
		metadata, mapErr := toAPISoftwareSourceCodeMetadata(v.GetSoftwareSourceCode())
		if mapErr != nil {
			return gatewayapi.ResourceVersionMetadata{}, mapErr
		}
		return gatewayapi.NewSoftwareSourceCodeResourceMetadataResourceVersionMetadata(metadata), nil
	default:
		return gatewayapi.ResourceVersionMetadata{}, errors.New("resource version metadata is nil or unsupported")
	}
}

func toAPIDatasetMetadata(v *metadatalifecyclev1.DatasetResourceMetadata) (gatewayapi.DatasetResourceMetadata, error) {
	var err error
	result := gatewayapi.DatasetResourceMetadata{
		ResourceType:              gatewayapi.DatasetResourceMetadataResourceTypeDataset,
		Title:                     v.GetTitle(),
		Description:               v.GetDescription(),
		Keywords:                  toAPIKeywords(v.GetKeywords()),
		ConformsTo:                toAPINilString(v.ConformsTo),
		Provenance:                toAPINilString(v.Provenance),
		Version:                   toAPINilString(v.Version),
		SpatialResolutionInMeters: toAPINilFloat64(v.SpatialResolutionInMeters),
		TemporalResolution:        toAPINilFloat64(v.TemporalResolution),
		SpatialCoverage:           toAPINilString(v.SpatialCoverage),
		Created:                   toAPINilTime(v.Created),
		Updated:                   toAPINilTime(v.Updated),
	}
	for i, source := range v.GetDataSource() {
		parsed, err := parseURI(source)
		if err != nil {
			return gatewayapi.DatasetResourceMetadata{}, fmt.Errorf("decode upstream dataset.data_source[%d]: %w", i, err)
		}
		result.DataSource = append(result.DataSource, parsed)
	}
	if err := setProtoOptURI(&result.QualityAnnotation, v.QualityAnnotation); err != nil {
		return gatewayapi.DatasetResourceMetadata{}, fmt.Errorf("decode upstream dataset.quality_annotation: %w", err)
	}
	result.Type, err = toAPIDatasetType(v.Type)
	if err != nil {
		return gatewayapi.DatasetResourceMetadata{}, err
	}
	result.AccrualPeriodicity, err = toAPIDatasetAccrualPeriodicity(v.AccrualPeriodicity)
	if err != nil {
		return gatewayapi.DatasetResourceMetadata{}, err
	}
	result.AccessRight, err = toAPIDatasetAccessRight(v.AccessRight)
	if err != nil {
		return gatewayapi.DatasetResourceMetadata{}, err
	}
	if temporal := v.GetTemporalCoverage(); temporal != nil {
		result.TemporalCoverage = gatewayapi.NewOptTemporalCoverage(gatewayapi.TemporalCoverage{
			Start: toAPINilTime(temporal.Start),
			End:   toAPINilTime(temporal.End),
		})
	}
	if geological := v.GetGeologicalTemporalCoverage(); geological != nil {
		result.GeologicalTemporalCoverage = gatewayapi.NewOptGeologicalTemporalCoverage(gatewayapi.GeologicalTemporalCoverage{
			StartMya: toAPINilFloat64(geological.StartMya),
			EndMya:   toAPINilFloat64(geological.EndMya),
		})
	}
	for _, value := range v.PersistentIdentifiers {
		if value == nil {
			continue
		}
		mapped, err := toAPIIdentifier(value)
		if err != nil {
			return gatewayapi.DatasetResourceMetadata{}, err
		}
		result.PersistentIdentifiers = append(result.PersistentIdentifiers, mapped)
	}
	for _, value := range v.ContactPoints {
		mapped, err := parseUUID("dataset.contact_point_id", value)
		if err != nil {
			return gatewayapi.DatasetResourceMetadata{}, err
		}
		result.ContactPoints = append(result.ContactPoints, mapped)
	}
	result.Providers, err = toAPIReferences(v.Providers, "dataset.provider_id")
	if err != nil {
		return gatewayapi.DatasetResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "dataset.category_id")
	if err != nil {
		return gatewayapi.DatasetResourceMetadata{}, err
	}
	for _, value := range v.Distributions {
		if value == nil {
			continue
		}
		mapped, err := toAPIDistribution(value)
		if err != nil {
			return gatewayapi.DatasetResourceMetadata{}, err
		}
		result.Distributions = append(result.Distributions, mapped)
	}
	return result, nil
}

func toAPISoftwareApplicationMetadata(v *metadatalifecyclev1.SoftwareApplicationResourceMetadata) (gatewayapi.SoftwareApplicationResourceMetadata, error) {
	var err error
	result := gatewayapi.SoftwareApplicationResourceMetadata{
		ResourceType:    gatewayapi.SoftwareApplicationResourceMetadataResourceTypeSoftwareApplication,
		Name:            v.GetName(),
		Description:     v.GetDescription(),
		License:         toAPINilString(v.License),
		Version:         toAPINilString(v.Version),
		Keywords:        toAPIKeywords(v.Keywords),
		Requirements:    toAPINilString(v.Requirements),
		OperatingSystem: toAPINilString(v.OperatingSystem),
	}
	if err := setProtoOptURI(&result.MainEntityOfPage, v.MainEntityOfPage); err != nil {
		return gatewayapi.SoftwareApplicationResourceMetadata{}, fmt.Errorf("decode upstream software_application.main_entity_of_page: %w", err)
	}
	if err := setProtoOptURI(&result.DownloadURL, v.DownloadUrl); err != nil {
		return gatewayapi.SoftwareApplicationResourceMetadata{}, fmt.Errorf("decode upstream software_application.download_url: %w", err)
	}
	result.Creators, err = toAPIReferences(v.Creators, "software_application.creator_id")
	if err != nil {
		return gatewayapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "software_application.category_id")
	if err != nil {
		return gatewayapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.Identifiers, err = toAPIIdentifiers(v.Identifiers)
	if err != nil {
		return gatewayapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.ContactPoints, err = toAPIUUIDs(v.ContactPoints, "software_application.contact_point_id")
	return result, err
}

func toAPISoftwareSourceCodeMetadata(v *metadatalifecyclev1.SoftwareSourceCodeResourceMetadata) (gatewayapi.SoftwareSourceCodeResourceMetadata, error) {
	var err error
	result := gatewayapi.SoftwareSourceCodeResourceMetadata{
		ResourceType:         gatewayapi.SoftwareSourceCodeResourceMetadataResourceTypeSoftwareSourceCode,
		Name:                 v.GetName(),
		Description:          v.GetDescription(),
		ProgrammingLanguage:  toAPINilString(v.ProgrammingLanguage),
		Keywords:             toAPIKeywords(v.Keywords),
		License:              toAPINilString(v.License),
		SoftwareRequirements: toAPINilString(v.SoftwareRequirements),
		RuntimePlatform:      toAPINilString(v.RuntimePlatform),
		Version:              toAPINilString(v.Version),
	}
	if err := setProtoOptURI(&result.Repository, v.Repository); err != nil {
		return gatewayapi.SoftwareSourceCodeResourceMetadata{}, fmt.Errorf("decode upstream software_source_code.repository: %w", err)
	}
	if err := setProtoOptURI(&result.MainEntityOfPage, v.MainEntityOfPage); err != nil {
		return gatewayapi.SoftwareSourceCodeResourceMetadata{}, fmt.Errorf("decode upstream software_source_code.main_entity_of_page: %w", err)
	}
	result.Creators, err = toAPIReferences(v.Creators, "software_source_code.creator_id")
	if err != nil {
		return gatewayapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "software_source_code.category_id")
	if err != nil {
		return gatewayapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.Identifiers, err = toAPIIdentifiers(v.Identifiers)
	if err != nil {
		return gatewayapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.ContactPoints, err = toAPIUUIDs(v.ContactPoints, "software_source_code.contact_point_id")
	return result, err
}

func toAPIReferences(values []*metadatalifecyclev1.EntityReference, field string) ([]gatewayapi.ResourceVersionReference, error) {
	result := make([]gatewayapi.ResourceVersionReference, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		id, err := parseUUID(field, value.GetId())
		if err != nil {
			return nil, err
		}
		result = append(result, gatewayapi.ResourceVersionReference{
			ID:   id,
			Name: value.GetName(),
		})
	}
	return result, nil
}

func toAPIIdentifiers(values []*metadatalifecyclev1.VersionedIdentifier) ([]gatewayapi.VersionedIdentifier, error) {
	result := make([]gatewayapi.VersionedIdentifier, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		mapped, err := toAPIIdentifier(value)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIIdentifier(value *metadatalifecyclev1.VersionedIdentifier) (gatewayapi.VersionedIdentifier, error) {
	id, err := parseUUID("identifier.id", value.GetId())
	if err != nil {
		return gatewayapi.VersionedIdentifier{}, err
	}

	resourceID, err := parseUUID("identifier.resource_id", value.GetResourceId())
	if err != nil {
		return gatewayapi.VersionedIdentifier{}, err
	}

	return gatewayapi.VersionedIdentifier{
		ID:         id,
		ResourceID: resourceID,
		Type:       value.GetType(),
		Value:      value.GetValue(),
	}, nil
}

func toAPIUUIDs(values []string, field string) ([]uuid.UUID, error) {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := parseUUID(field, value)
		if err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}
