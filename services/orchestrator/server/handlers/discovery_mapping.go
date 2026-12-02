package handlers

import (
	"errors"
	"fmt"
	"time"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoSearchResourcesRequest(value orchestratorapi.DiscoverResourcesParams) (*scientificmetadatav1.SearchResourcesRequest, error) {
	result := &scientificmetadatav1.SearchResourcesRequest{
		Keywords: toProtoKeywords(value.Keywords),
	}
	for _, provider := range value.Provider {
		result.ProviderIds = append(result.ProviderIds, provider.String())
	}
	if value.Q.Set {
		result.Query = new(value.Q.Value)
	}
	if value.GroupId.Set {
		result.GroupId = new(value.GroupId.Value.String())
	}
	if value.EditorId.Set {
		result.EditorId = new(value.EditorId.Value)
	}
	if value.SpatialFilter.Set {
		result.SpatialFilter = new(value.SpatialFilter.Value)
	}
	if value.DateFrom.Set {
		result.DateFrom = timestamppb.New(value.DateFrom.Value)
	}
	if value.DateTo.Set {
		result.DateTo = timestamppb.New(value.DateTo.Value)
	}

	for _, resourceType := range value.Type {
		mapped, err := toProtoDiscoveryResourceType(resourceType)
		if err != nil {
			return nil, err
		}
		result.ResourceTypes = append(result.ResourceTypes, mapped)
	}
	for _, concept := range value.ConceptId {
		result.ConceptIds = append(result.ConceptIds, uuid.UUID(concept).String())
	}
	for _, status := range value.VersioningStatus {
		mapped, err := toProtoDiscoveryStatus(status)
		if err != nil {
			return nil, err
		}
		result.VersioningStatuses = append(result.VersioningStatuses, mapped)
	}
	return result, nil
}

func toProtoDiscoveryResourceType(value orchestratorapi.DiscoveryResourceType) (scientificmetadatav1.ResourceType, error) {
	switch value {
	case orchestratorapi.DiscoveryResourceTypeDataset:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_DATASET, nil
	case orchestratorapi.DiscoveryResourceTypeSoftwareApplication:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION, nil
	case orchestratorapi.DiscoveryResourceTypeSoftwareSourceCode:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE, nil
	default:
		return 0, fmt.Errorf("invalid discovery resource type %q", value)
	}
}

func toProtoDiscoveryStatus(value orchestratorapi.VersioningStatus) (scientificmetadatav1.VersioningStatus, error) {
	switch value {
	case orchestratorapi.VersioningStatusPUBLISHED:
		return scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_PUBLISHED, nil
	case orchestratorapi.VersioningStatusDRAFT:
		return scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_DRAFT, nil
	case orchestratorapi.VersioningStatusSUBMITTED:
		return scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_SUBMITTED, nil
	case orchestratorapi.VersioningStatusARCHIVED:
		return scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_ARCHIVED, nil
	case orchestratorapi.VersioningStatusREJECTED:
		return scientificmetadatav1.VersioningStatus_VERSIONING_STATUS_REJECTED, nil
	default:
		return 0, fmt.Errorf("invalid discovery versioning status %q", value)
	}
}

type apiDiscoveryCommon struct {
	ResourceID uuid.UUID
	VersionID  uuid.UUID
	Name       string
	Status     orchestratorapi.VersioningStatus
	UpdatedAt  time.Time
	Concept    orchestratorapi.Reference
	CreatedBy  orchestratorapi.OptReference
	Group      orchestratorapi.Reference
}

func toAPIDiscoveryCommon(resourceID, versionID, name string, status scientificmetadatav1.VersioningStatus, updatedAt *timestamppb.Timestamp, concept *scientificmetadatav1.EntityReference, createdBy *scientificmetadatav1.UserReference, group *scientificmetadatav1.EntityReference) (apiDiscoveryCommon, error) {
	parsedResourceID, err := parseUUID("discovery.resource_id", resourceID)
	if err != nil {
		return apiDiscoveryCommon{}, err
	}
	parsedVersionID, err := parseUUID("discovery.version_id", versionID)
	if err != nil {
		return apiDiscoveryCommon{}, err
	}
	if updatedAt == nil {
		return apiDiscoveryCommon{}, errors.New("discovery.updated_at is required")
	}
	if err := updatedAt.CheckValid(); err != nil {
		return apiDiscoveryCommon{}, fmt.Errorf("invalid discovery.updated_at: %w", err)
	}
	parsedGroup, err := toAPIDiscoveryReference(group)
	if err != nil {
		return apiDiscoveryCommon{}, err
	}
	parsedStatus, err := toAPIVersioningStatus(status)
	if err != nil {
		return apiDiscoveryCommon{}, err
	}
	parsedConcept, err := toAPIDiscoveryReference(concept)
	if err != nil {
		return apiDiscoveryCommon{}, err
	}

	common := apiDiscoveryCommon{
		ResourceID: parsedResourceID,
		VersionID:  parsedVersionID,
		Name:       name,
		Status:     parsedStatus,
		UpdatedAt:  updatedAt.AsTime(),
		Concept:    parsedConcept,
		Group:      parsedGroup,
	}
	if createdBy != nil {
		value, err := toAPIDiscoveryUserReference(createdBy)
		if err != nil {
			return apiDiscoveryCommon{}, err
		}
		common.CreatedBy = orchestratorapi.NewOptReference(value)
	}
	return common, nil
}

func toAPIDiscovery(value *scientificmetadatav1.DiscoveryItem) (orchestratorapi.DiscoveryItem, error) {
	if value == nil {
		return orchestratorapi.DiscoveryItem{}, errors.New("discovery item is nil")
	}
	if item := value.GetDataset(); item != nil {
		common, err := toAPIDiscoveryCommon(item.ResourceId, item.VersionId, item.Name, item.Status, item.UpdatedAt, item.Concept, item.CreatedBy, item.Group)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		providers, err := toAPIDiscoveryReferences(item.Providers)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		categories, err := toAPIDiscoveryReferences(item.Categories)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		distributions, err := toAPIDiscoveryDistributions(item.Distributions)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		return orchestratorapi.NewDatasetDiscoveryItemDiscoveryItem(orchestratorapi.DatasetDiscoveryItem{
			Type:          orchestratorapi.DatasetDiscoveryItemTypeDataset,
			ResourceID:    common.ResourceID,
			VersionID:     common.VersionID,
			Name:          common.Name,
			Status:        common.Status,
			UpdatedAt:     common.UpdatedAt,
			Concept:       common.Concept,
			CreatedBy:     common.CreatedBy,
			Group:         common.Group,
			Providers:     providers,
			Categories:    categories,
			Distributions: distributions,
		}), nil
	}
	if item := value.GetSoftwareApplication(); item != nil {
		common, creators, categories, err := toAPISoftwareDiscoveryFields(item.ResourceId, item.VersionId, item.Name, item.Status, item.UpdatedAt, item.Concept, item.CreatedBy, item.Group, item.Creators, item.Categories)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		return orchestratorapi.NewSoftwareApplicationDiscoveryItemDiscoveryItem(orchestratorapi.SoftwareApplicationDiscoveryItem{
			Type:       orchestratorapi.SoftwareApplicationDiscoveryItemTypeSoftwareApplication,
			ResourceID: common.ResourceID,
			VersionID:  common.VersionID,
			Name:       common.Name,
			Status:     common.Status,
			UpdatedAt:  common.UpdatedAt,
			Concept:    common.Concept,
			CreatedBy:  common.CreatedBy,
			Group:      common.Group,
			Creators:   creators,
			Categories: categories,
		}), nil
	}
	if item := value.GetSoftwareSourceCode(); item != nil {
		common, creators, categories, err := toAPISoftwareDiscoveryFields(item.ResourceId, item.VersionId, item.Name, item.Status, item.UpdatedAt, item.Concept, item.CreatedBy, item.Group, item.Creators, item.Categories)
		if err != nil {
			return orchestratorapi.DiscoveryItem{}, err
		}
		return orchestratorapi.NewSoftwareSourceCodeDiscoveryItemDiscoveryItem(orchestratorapi.SoftwareSourceCodeDiscoveryItem{
			Type:       orchestratorapi.SoftwareSourceCodeDiscoveryItemTypeSoftwareSourceCode,
			ResourceID: common.ResourceID,
			VersionID:  common.VersionID,
			Name:       common.Name,
			Status:     common.Status,
			UpdatedAt:  common.UpdatedAt,
			Concept:    common.Concept,
			CreatedBy:  common.CreatedBy,
			Group:      common.Group,
			Creators:   creators,
			Categories: categories,
		}), nil
	}
	return orchestratorapi.DiscoveryItem{}, errors.New("discovery item resource is required")
}

func toAPISoftwareDiscoveryFields(resourceID, versionID, name string, status scientificmetadatav1.VersioningStatus, updatedAt *timestamppb.Timestamp, concept *scientificmetadatav1.EntityReference, createdBy *scientificmetadatav1.UserReference, group *scientificmetadatav1.EntityReference, creators, categories []*scientificmetadatav1.EntityReference) (apiDiscoveryCommon, []orchestratorapi.Reference, []orchestratorapi.Reference, error) {
	common, err := toAPIDiscoveryCommon(resourceID, versionID, name, status, updatedAt, concept, createdBy, group)
	if err != nil {
		return apiDiscoveryCommon{}, nil, nil, err
	}
	creatorReferences, err := toAPIDiscoveryReferences(creators)
	if err != nil {
		return apiDiscoveryCommon{}, nil, nil, err
	}
	categoryReferences, err := toAPIDiscoveryReferences(categories)
	if err != nil {
		return apiDiscoveryCommon{}, nil, nil, err
	}
	return common, creatorReferences, categoryReferences, nil
}

func toAPIDiscoveryUserReference(value *scientificmetadatav1.UserReference) (orchestratorapi.Reference, error) {
	if value == nil {
		return orchestratorapi.Reference{}, errors.New("discovery user reference is required")
	}
	return orchestratorapi.Reference{
		ID:   value.Id,
		Name: value.Name,
	}, nil
}

func toAPIDiscoveryReference(value *scientificmetadatav1.EntityReference) (orchestratorapi.Reference, error) {
	if value == nil {
		return orchestratorapi.Reference{}, errors.New("discovery reference is required")
	}
	return orchestratorapi.Reference{ID: value.Id, Name: value.Name}, nil
}

func toAPIDiscoveryReferences(values []*scientificmetadatav1.EntityReference) ([]orchestratorapi.Reference, error) {
	result := make([]orchestratorapi.Reference, 0, len(values))
	for _, value := range values {
		mapped, err := toAPIDiscoveryReference(value)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIDiscoveryDistributions(values []*scientificmetadatav1.DiscoveryDistribution) ([]orchestratorapi.DiscoveryDistribution, error) {
	result := make([]orchestratorapi.DiscoveryDistribution, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, errors.New("discovery distribution is required")
		}
		if service := value.GetWebService(); service != nil {
			id, err := parseUUID("discovery distribution.id", service.Id)
			if err != nil {
				return nil, err
			}
			serviceType, err := toAPIWebServiceType(service.WebServiceType)
			if err != nil {
				return nil, err
			}
			visibleOn, err := toAPIWebServiceVisibleOn(service.VisibleOn)
			if err != nil {
				return nil, err
			}
			mapped := orchestratorapi.DiscoveryWebServiceDistribution{
				ID:             id,
				Name:           service.Name,
				Type:           orchestratorapi.DiscoveryWebServiceDistributionTypeWEBSERVICE,
				WebServiceType: serviceType,
				VisibleOn:      visibleOn,
			}
			if service.Provider != nil {
				provider, err := toAPIDiscoveryReference(service.Provider)
				if err != nil {
					return nil, err
				}
				mapped.Provider = orchestratorapi.NewOptReference(provider)
			}
			result = append(result, orchestratorapi.NewDiscoveryWebServiceDistributionDiscoveryDistribution(mapped))
			continue
		}
		if file := value.GetDownloadableFile(); file != nil {
			id, err := parseUUID("discovery distribution.id", file.Id)
			if err != nil {
				return nil, err
			}
			result = append(result, orchestratorapi.NewDiscoveryDownloadableFileDistributionDiscoveryDistribution(orchestratorapi.DiscoveryDownloadableFileDistribution{
				ID:   id,
				Name: file.Name,
				Type: orchestratorapi.DiscoveryDownloadableFileDistributionTypeDOWNLOADABLEFILE,
			}))
			continue
		}
		return nil, errors.New("discovery distribution delivery is required")
	}
	return result, nil
}
