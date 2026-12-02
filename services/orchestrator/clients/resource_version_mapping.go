package clients

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
)

func toProtoResourceType(resourceType domain.ResourceType) (scientificmetadatav1.ResourceType, error) {
	switch resourceType {
	case domain.ResourceTypeDataset:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_DATASET, nil
	case domain.ResourceTypeSoftwareApplication:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION, nil
	case domain.ResourceTypeSoftwareSourceCode:
		return scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE, nil
	default:
		return 0, fmt.Errorf("unknown resource type %q", resourceType)
	}
}

func fromProtoResourceVersion(resource *scientificmetadatav1.ResourceVersion) (domain.ResourceVersion, error) {
	if resource == nil {
		return domain.ResourceVersion{}, fmt.Errorf("scientific-metadata returned an empty resource version")
	}
	return domain.ResourceVersion{IsDataset: resource.GetDataset() != nil}, nil
}
