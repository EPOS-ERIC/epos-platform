package handlers

import (
	"errors"
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toAPIResourceVersion(v *scientificmetadatav1.ResourceVersion, enrichment domain.ResourceVersion) (orchestratorapi.ResourceVersion, error) {
	if v == nil {
		return orchestratorapi.ResourceVersion{}, errors.New("decode scientific-metadata resource record: response is empty")
	}

	status, err := toAPIVersioningStatus(v.Status)
	if err != nil {
		return orchestratorapi.ResourceVersion{}, err
	}

	resourceID, err := parseUUID("resource_version.resource_id", v.ResourceId)
	if err != nil {
		return orchestratorapi.ResourceVersion{}, err
	}

	versionID, err := parseUUID("resource_version.id", v.Id)
	if err != nil {
		return orchestratorapi.ResourceVersion{}, err
	}

	groupID, err := parseUUID("resource_version.group_id", v.GroupId)
	if err != nil {
		return orchestratorapi.ResourceVersion{}, err
	}

	metadata, err := toAPIResourceMetadata(v)
	if err != nil {
		return orchestratorapi.ResourceVersion{}, err
	}

	if metadata.IsDatasetResourceMetadata() {
		metadata.DatasetResourceMetadata = withAvailableConversions(metadata.DatasetResourceMetadata, enrichment.ConversionsByDistribution)
	}

	var rejectionNote orchestratorapi.OptString
	if v.RejectionNote != nil {
		rejectionNote = orchestratorapi.NewOptString(*v.RejectionNote)
	}
	rejectedBy := orchestratorapi.OptString{}
	if v.RejectedBy != nil {
		rejectedBy = orchestratorapi.NewOptString(*v.RejectedBy)
	}
	rejectedAt := orchestratorapi.OptDateTime{}
	if v.RejectedAt != nil {
		rejectedAt = orchestratorapi.NewOptDateTime(v.RejectedAt.AsTime())
	}
	return orchestratorapi.ResourceVersion{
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

func toAPIResourceVersionSummaries(values []*scientificmetadatav1.ResourceVersionSummary) ([]orchestratorapi.ResourceVersionSummary, error) {
	result := make([]orchestratorapi.ResourceVersionSummary, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, errors.New("decode scientific-metadata resource version summary: response is empty")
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

		mapped := orchestratorapi.ResourceVersionSummary{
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

func toAPIDiscoveryResourceType(value scientificmetadatav1.ResourceType) (orchestratorapi.DiscoveryResourceType, error) {
	switch value {
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_DATASET:
		return orchestratorapi.DiscoveryResourceTypeDataset, nil
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION:
		return orchestratorapi.DiscoveryResourceTypeSoftwareApplication, nil
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE:
		return orchestratorapi.DiscoveryResourceTypeSoftwareSourceCode, nil
	default:
		return "", errors.New("unknown resource type")
	}
}

func setAPINilDateTime(out *orchestratorapi.NilDateTime, value *timestamppb.Timestamp) {
	if value == nil {
		out.SetToNull()
		return
	}
	out.SetTo(value.AsTime())
}

func toAPIVersioningStatus(status scientificmetadatav1.VersioningStatus) (orchestratorapi.VersioningStatus, error) {
	switch status {
	case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_PUBLISHED:
		return orchestratorapi.VersioningStatusPUBLISHED, nil
	case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_DRAFT:
		return orchestratorapi.VersioningStatusDRAFT, nil
	case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_SUBMITTED:
		return orchestratorapi.VersioningStatusSUBMITTED, nil
	case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_ARCHIVED:
		return orchestratorapi.VersioningStatusARCHIVED, nil
	case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_REJECTED:
		return orchestratorapi.VersioningStatusREJECTED, nil
	default:
		return "", errors.New("unknown versioning status")
	}
}

func toAPIResourceMetadata(v *scientificmetadatav1.ResourceVersion) (orchestratorapi.ResourceVersionMetadata, error) {
	switch {
	case v.GetDataset() != nil:
		metadata, err := toAPIDatasetMetadata(v.GetDataset())
		if err != nil {
			return orchestratorapi.ResourceVersionMetadata{}, err
		}
		return orchestratorapi.NewDatasetResourceMetadataResourceVersionMetadata(metadata), nil
	case v.GetSoftwareApplication() != nil:
		metadata, mapErr := toAPISoftwareApplicationMetadata(v.GetSoftwareApplication())
		if mapErr != nil {
			return orchestratorapi.ResourceVersionMetadata{}, mapErr
		}
		return orchestratorapi.NewSoftwareApplicationResourceMetadataResourceVersionMetadata(metadata), nil
	case v.GetSoftwareSourceCode() != nil:
		metadata, mapErr := toAPISoftwareSourceCodeMetadata(v.GetSoftwareSourceCode())
		if mapErr != nil {
			return orchestratorapi.ResourceVersionMetadata{}, mapErr
		}
		return orchestratorapi.NewSoftwareSourceCodeResourceMetadataResourceVersionMetadata(metadata), nil
	default:
		return orchestratorapi.ResourceVersionMetadata{}, errors.New("resource version metadata is nil or unsupported")
	}
}

func toAPIDatasetMetadata(v *scientificmetadatav1.DatasetResourceMetadata) (orchestratorapi.DatasetResourceMetadata, error) {
	var err error
	result := orchestratorapi.DatasetResourceMetadata{
		ResourceType:              orchestratorapi.DatasetResourceMetadataResourceTypeDataset,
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
			return orchestratorapi.DatasetResourceMetadata{}, fmt.Errorf("decode upstream dataset.data_source[%d]: %w", i, err)
		}
		result.DataSource = append(result.DataSource, parsed)
	}
	if err := setProtoOptURI(&result.QualityAnnotation, v.QualityAnnotation); err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, fmt.Errorf("decode upstream dataset.quality_annotation: %w", err)
	}
	result.Type, err = toAPIDatasetType(v.Type)
	if err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, err
	}
	result.AccrualPeriodicity, err = toAPIDatasetAccrualPeriodicity(v.AccrualPeriodicity)
	if err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, err
	}
	result.AccessRight, err = toAPIDatasetAccessRight(v.AccessRight)
	if err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, err
	}
	if temporal := v.GetTemporalCoverage(); temporal != nil {
		result.TemporalCoverage = orchestratorapi.NewOptTemporalCoverage(orchestratorapi.TemporalCoverage{
			Start: toAPINilTime(temporal.Start),
			End:   toAPINilTime(temporal.End),
		})
	}
	if geological := v.GetGeologicalTemporalCoverage(); geological != nil {
		result.GeologicalTemporalCoverage = orchestratorapi.NewOptGeologicalTemporalCoverage(orchestratorapi.GeologicalTemporalCoverage{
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
			return orchestratorapi.DatasetResourceMetadata{}, err
		}
		result.PersistentIdentifiers = append(result.PersistentIdentifiers, mapped)
	}
	for _, value := range v.ContactPoints {
		mapped, err := parseUUID("dataset.contact_point_id", value)
		if err != nil {
			return orchestratorapi.DatasetResourceMetadata{}, err
		}
		result.ContactPoints = append(result.ContactPoints, mapped)
	}
	result.Providers, err = toAPIReferences(v.Providers, "dataset.provider_id")
	if err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "dataset.category_id")
	if err != nil {
		return orchestratorapi.DatasetResourceMetadata{}, err
	}
	for _, value := range v.Distributions {
		if value == nil {
			continue
		}
		mapped, err := toAPIDistribution(value)
		if err != nil {
			return orchestratorapi.DatasetResourceMetadata{}, err
		}
		result.Distributions = append(result.Distributions, mapped)
	}
	return result, nil
}

func toAPISoftwareApplicationMetadata(v *scientificmetadatav1.SoftwareApplicationResourceMetadata) (orchestratorapi.SoftwareApplicationResourceMetadata, error) {
	var err error
	result := orchestratorapi.SoftwareApplicationResourceMetadata{
		ResourceType:    orchestratorapi.SoftwareApplicationResourceMetadataResourceTypeSoftwareApplication,
		Name:            v.GetName(),
		Description:     v.GetDescription(),
		License:         toAPINilString(v.License),
		Version:         toAPINilString(v.Version),
		Keywords:        toAPIKeywords(v.Keywords),
		Requirements:    toAPINilString(v.Requirements),
		OperatingSystem: toAPINilString(v.OperatingSystem),
	}
	if err := setProtoOptURI(&result.MainEntityOfPage, v.MainEntityOfPage); err != nil {
		return orchestratorapi.SoftwareApplicationResourceMetadata{}, fmt.Errorf("decode upstream software_application.main_entity_of_page: %w", err)
	}
	if err := setProtoOptURI(&result.DownloadURL, v.DownloadUrl); err != nil {
		return orchestratorapi.SoftwareApplicationResourceMetadata{}, fmt.Errorf("decode upstream software_application.download_url: %w", err)
	}
	result.Creators, err = toAPIReferences(v.Creators, "software_application.creator_id")
	if err != nil {
		return orchestratorapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "software_application.category_id")
	if err != nil {
		return orchestratorapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.Identifiers, err = toAPIIdentifiers(v.Identifiers)
	if err != nil {
		return orchestratorapi.SoftwareApplicationResourceMetadata{}, err
	}
	result.ContactPoints, err = toAPIUUIDs(v.ContactPoints, "software_application.contact_point_id")
	return result, err
}

func toAPISoftwareSourceCodeMetadata(v *scientificmetadatav1.SoftwareSourceCodeResourceMetadata) (orchestratorapi.SoftwareSourceCodeResourceMetadata, error) {
	var err error
	result := orchestratorapi.SoftwareSourceCodeResourceMetadata{
		ResourceType:         orchestratorapi.SoftwareSourceCodeResourceMetadataResourceTypeSoftwareSourceCode,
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
		return orchestratorapi.SoftwareSourceCodeResourceMetadata{}, fmt.Errorf("decode upstream software_source_code.repository: %w", err)
	}
	if err := setProtoOptURI(&result.MainEntityOfPage, v.MainEntityOfPage); err != nil {
		return orchestratorapi.SoftwareSourceCodeResourceMetadata{}, fmt.Errorf("decode upstream software_source_code.main_entity_of_page: %w", err)
	}
	result.Creators, err = toAPIReferences(v.Creators, "software_source_code.creator_id")
	if err != nil {
		return orchestratorapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.Categories, err = toAPIReferences(v.Categories, "software_source_code.category_id")
	if err != nil {
		return orchestratorapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.Identifiers, err = toAPIIdentifiers(v.Identifiers)
	if err != nil {
		return orchestratorapi.SoftwareSourceCodeResourceMetadata{}, err
	}
	result.ContactPoints, err = toAPIUUIDs(v.ContactPoints, "software_source_code.contact_point_id")
	return result, err
}

func toAPIReferences(values []*scientificmetadatav1.EntityReference, field string) ([]orchestratorapi.ResourceVersionReference, error) {
	result := make([]orchestratorapi.ResourceVersionReference, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		id, err := parseUUID(field, value.GetId())
		if err != nil {
			return nil, err
		}
		result = append(result, orchestratorapi.ResourceVersionReference{
			ID:   id,
			Name: value.GetName(),
		})
	}
	return result, nil
}

func toAPIIdentifiers(values []*scientificmetadatav1.VersionedIdentifier) ([]orchestratorapi.VersionedIdentifier, error) {
	result := make([]orchestratorapi.VersionedIdentifier, 0, len(values))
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

func toAPIIdentifier(value *scientificmetadatav1.VersionedIdentifier) (orchestratorapi.VersionedIdentifier, error) {
	id, err := parseUUID("identifier.id", value.GetId())
	if err != nil {
		return orchestratorapi.VersionedIdentifier{}, err
	}

	resourceID, err := parseUUID("identifier.resource_id", value.GetResourceId())
	if err != nil {
		return orchestratorapi.VersionedIdentifier{}, err
	}

	return orchestratorapi.VersionedIdentifier{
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
