package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func toAPIProtoCategory(v *scientificmetadatav1.CanonicalCategory) (orchestratorapi.Category, error) {
	if v == nil {
		return orchestratorapi.Category{}, fmt.Errorf("decode scientific-metadata category: response is empty")
	}
	id, err := parseUUID("category.id", v.Id)
	if err != nil {
		return orchestratorapi.Category{}, err
	}
	groupID, err := parseUUID("category.group_id", v.GroupId)
	if err != nil {
		return orchestratorapi.Category{}, err
	}
	result := orchestratorapi.Category{ID: id, GroupID: groupID, Name: v.Name}
	if v.ParentCategoryId != nil {
		parentID, err := parseUUID("category.parent_category_id", *v.ParentCategoryId)
		if err != nil {
			return orchestratorapi.Category{}, err
		}
		result.ParentCategoryID.SetTo(parentID)
	} else {
		result.ParentCategoryID.SetToNull()
	}
	return result, nil
}
