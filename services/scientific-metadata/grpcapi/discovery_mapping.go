package grpcapi

import (
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/google/uuid"
	"github.com/twpayne/go-geom"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toDomainDiscoveryFilter(value *scientificmetadatav1.SearchResourcesRequest) (domain.DiscoveryFilter, error) {
	query, err := optionalDiscoveryString(value.Query, "query")
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	groupID, err := optionalDiscoveryUUID(value.GroupId, "group id")
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	spatialFilter, err := optionalDiscoverySpatialFilter(value.SpatialFilter)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	dateFrom, err := timestampInput(value.DateFrom)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	dateTo, err := timestampInput(value.DateTo)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	providers, err := resourceParseUUIDs(value.ProviderIds, "provider id", "providerIds")
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}

	resourceTypes, err := toDomainDiscoveryResourceTypes(value.ResourceTypes)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	concepts, err := toDomainDiscoveryConcepts(value.ConceptIds)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	statuses, err := toDomainDiscoveryStatuses(value.VersioningStatuses)
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}
	editorID, err := optionalDiscoveryString(value.EditorId, "editor id")
	if err != nil {
		return domain.DiscoveryFilter{}, err
	}

	filter := domain.DiscoveryFilter{
		Query:              query,
		Types:              resourceTypes,
		Concepts:           concepts,
		GroupID:            groupID,
		SpatialFilter:      spatialFilter,
		DateFrom:           dateFrom,
		DateTo:             dateTo,
		Providers:          providers,
		Keywords:           value.Keywords,
		EditorID:           editorID,
		VersioningStatuses: statuses,
	}
	if err := filter.Normalize(); err != nil {
		return domain.DiscoveryFilter{}, err
	}
	return filter, nil
}

func optionalDiscoveryString(value *string, field string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	if *value == "" {
		return nil, apperror.New(apperror.CodeValidationFailed, fmt.Sprintf("%s must not be empty", field))
	}
	return value, nil
}

func optionalDiscoveryUUID(value *string, field string) (*uuid.UUID, error) {
	if value == nil {
		return nil, nil
	}
	id, err := uuid.Parse(*value)
	if err != nil || id == uuid.Nil {
		return nil, apperror.New(apperror.CodeValidationFailed, fmt.Sprintf("invalid %s", field))
	}
	return &id, nil
}

func optionalDiscoverySpatialFilter(value *string) (geom.T, error) {
	if value == nil {
		return nil, nil
	}
	filter, err := domain.ParseSpatialFilter(*value)
	if err != nil {
		return nil, err
	}
	return filter, nil
}

func toDomainDiscoveryResourceTypes(values []scientificmetadatav1.ResourceType) ([]domain.ResourceType, error) {
	result := make([]domain.ResourceType, 0, len(values))
	for _, value := range values {
		resourceType, ok := toDomainResourceType(value)
		if !ok {
			cause := fmt.Errorf("unsupported resource type %q", value)
			return nil, apperror.Wrap(apperror.CodeValidationFailed, "", cause)
		}
		result = append(result, resourceType)
	}
	return result, nil
}

func toDomainDiscoveryConcepts(values []string) ([]uuid.UUID, error) {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			return nil, apperror.Wrap(apperror.CodeValidationFailed, "", fmt.Errorf("invalid discovery concept %q", value))
		}

		result = append(result, id)
	}

	return result, nil
}

func toDomainDiscoveryStatuses(values []scientificmetadatav1.VersioningStatus) ([]domain.Status, error) {
	result := make([]domain.Status, 0, len(values))
	for _, value := range values {
		switch value {
		case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_PUBLISHED:
			result = append(result, domain.Published)
		case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_DRAFT:
			result = append(result, domain.Draft)
		case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_SUBMITTED:
			result = append(result, domain.Submitted)
		case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_ARCHIVED:
			result = append(result, domain.Archived)
		case scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_REJECTED:
			result = append(result, domain.Rejected)
		default:
			cause := fmt.Errorf("unsupported discovery status %q", value)
			return nil, apperror.Wrap(apperror.CodeValidationFailed, "", cause)
		}
	}
	return result, nil
}

func toProtoDiscoveryResponse(values []domain.DiscoveryItem) (*scientificmetadatav1.SearchResourcesResponse, error) {
	items := make([]*scientificmetadatav1.DiscoveryItem, 0, len(values))
	for _, value := range values {
		item, err := toProtoDiscoveryItem(value)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &scientificmetadatav1.SearchResourcesResponse{Items: items}, nil
}

func toProtoDiscoveryItem(value domain.DiscoveryItem) (*scientificmetadatav1.DiscoveryItem, error) {
	resourceID := value.ResourceID.String()
	versionID := value.VersionID.String()
	name := value.Name
	resourceStatus := toGRPCVersioningStatus(value.Status)
	updatedAt := timestamppb.New(value.UpdatedAt)
	concept := toProtoDiscoveryReference(value.Concept)
	createdBy := toProtoDiscoveryCreatedBy(value.CreatedBy)
	group := toProtoDiscoveryReference(value.Group)
	switch value.Type {
	case domain.Dataset:
		distributions, err := toProtoDiscoveryDistributions(value.Distributions)
		if err != nil {
			return nil, err
		}
		return &scientificmetadatav1.DiscoveryItem{
			Resource: &scientificmetadatav1.DiscoveryItem_Dataset{
				Dataset: &scientificmetadatav1.DatasetDiscoveryItem{
					ResourceId:    resourceID,
					VersionId:     versionID,
					Name:          name,
					Status:        resourceStatus,
					UpdatedAt:     updatedAt,
					Concept:       concept,
					CreatedBy:     createdBy,
					Group:         group,
					Providers:     toProtoDiscoveryReferences(value.Providers),
					Categories:    toProtoDiscoveryReferences(value.Categories),
					Distributions: distributions,
				},
			},
		}, nil
	case domain.SoftwareApplication:
		return &scientificmetadatav1.DiscoveryItem{
			Resource: &scientificmetadatav1.DiscoveryItem_SoftwareApplication{
				SoftwareApplication: &scientificmetadatav1.SoftwareApplicationDiscoveryItem{
					ResourceId: resourceID,
					VersionId:  versionID,
					Name:       name,
					Status:     resourceStatus,
					UpdatedAt:  updatedAt,
					Concept:    concept,
					CreatedBy:  createdBy,
					Group:      group,
					Creators:   toProtoDiscoveryReferences(value.Creators),
					Categories: toProtoDiscoveryReferences(value.Categories),
				},
			},
		}, nil
	case domain.SoftwareSourceCode:
		return &scientificmetadatav1.DiscoveryItem{
			Resource: &scientificmetadatav1.DiscoveryItem_SoftwareSourceCode{
				SoftwareSourceCode: &scientificmetadatav1.SoftwareSourceCodeDiscoveryItem{
					ResourceId: resourceID,
					VersionId:  versionID,
					Name:       name,
					Status:     resourceStatus,
					UpdatedAt:  updatedAt,
					Concept:    concept,
					CreatedBy:  createdBy,
					Group:      group,
					Creators:   toProtoDiscoveryReferences(value.Creators),
					Categories: toProtoDiscoveryReferences(value.Categories),
				},
			},
		}, nil
	default:
		cause := fmt.Errorf("unsupported resource type %q", value.Type)
		return nil, apperror.Wrap(apperror.CodeInternal, "", cause)
	}
}

func toProtoDiscoveryCreatedBy(value *domain.DiscoveryCreatedBy) *scientificmetadatav1.UserReference {
	if value == nil {
		return nil
	}
	return &scientificmetadatav1.UserReference{Id: value.ID, Name: value.Name}
}

func toProtoDiscoveryReference(value domain.DiscoveryReference) *scientificmetadatav1.EntityReference {
	return &scientificmetadatav1.EntityReference{Id: value.ID.String(), Name: value.Name}
}

func toProtoDiscoveryReferences(values []domain.DiscoveryReference) []*scientificmetadatav1.EntityReference {
	result := make([]*scientificmetadatav1.EntityReference, 0, len(values))
	for _, value := range values {
		result = append(result, toProtoDiscoveryReference(value))
	}
	return result
}

func toProtoDiscoveryDistributions(values []domain.DiscoveryDistribution) ([]*scientificmetadatav1.DiscoveryDistribution, error) {
	result := make([]*scientificmetadatav1.DiscoveryDistribution, 0, len(values))
	for _, value := range values {
		var distribution *scientificmetadatav1.DiscoveryDistribution
		switch value.Type {
		case domain.DistributionTypeWebService:
			service := &scientificmetadatav1.DiscoveryWebServiceDistribution{
				Id:             value.ID.String(),
				Name:           value.Name,
				WebServiceType: webServiceTypeOutput(value.WebServiceType),
				VisibleOn:      webServiceVisibleOnOutput(value.VisibleOn),
			}
			if value.Provider != nil {
				service.Provider = toProtoDiscoveryReference(*value.Provider)
			}
			distribution = &scientificmetadatav1.DiscoveryDistribution{Delivery: &scientificmetadatav1.DiscoveryDistribution_WebService{WebService: service}}
		case domain.DistributionTypeDownloadableFile:
			distribution = &scientificmetadatav1.DiscoveryDistribution{Delivery: &scientificmetadatav1.DiscoveryDistribution_DownloadableFile{
				DownloadableFile: &scientificmetadatav1.DiscoveryDownloadableFileDistribution{Id: value.ID.String(), Name: value.Name},
			}}
		default:
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("unsupported distribution type %q", value.Type))
		}
		result = append(result, distribution)
	}
	return result, nil
}
