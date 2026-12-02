package handlers

import (
	"errors"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
)

func toProtoCreateResource(groupID string, q orchestratorapi.CreateResourceDraftRequest) (*scientificmetadatav1.CreateResourceRequest, orchestratorapi.WriteResourceType, error) {
	request := &scientificmetadatav1.CreateResourceRequest{GroupId: groupID}
	switch {
	case q.IsCreateDatasetResourceRequest():
		metadata, err := toProtoDatasetDraftMetadata(q.CreateDatasetResourceRequest.Metadata)
		if err != nil {
			return nil, "", err
		}
		request.Metadata = &scientificmetadatav1.CreateResourceRequest_Dataset{Dataset: metadata}
		return request, orchestratorapi.WriteResourceTypeDataset, nil
	case q.IsCreateSoftwareApplicationResourceRequest():
		metadata := toProtoSoftwareApplicationDraftMetadata(q.CreateSoftwareApplicationResourceRequest.Metadata)
		request.Metadata = &scientificmetadatav1.CreateResourceRequest_SoftwareApplication{SoftwareApplication: metadata}
		return request, orchestratorapi.WriteResourceTypeSoftwareApplication, nil
	case q.IsCreateSoftwareSourceCodeResourceRequest():
		metadata := toProtoSoftwareSourceCodeDraftMetadata(q.CreateSoftwareSourceCodeResourceRequest.Metadata)
		request.Metadata = &scientificmetadatav1.CreateResourceRequest_SoftwareSourceCode{SoftwareSourceCode: metadata}
		return request, orchestratorapi.WriteResourceTypeSoftwareSourceCode, nil
	default:
		return nil, "", errors.New("unsupported resource draft discriminator")
	}
}

func toProtoReplaceResourceDraft(q orchestratorapi.ReplaceResourceDraftRequest) (orchestratorapi.WriteResourceType, *scientificmetadatav1.ReplaceResourceDraftRequest, error) {
	request := &scientificmetadatav1.ReplaceResourceDraftRequest{}
	switch {
	case q.IsReplaceDatasetDraftRequest():
		metadata, err := toProtoDatasetDraftMetadata(q.ReplaceDatasetDraftRequest.Metadata)
		if err != nil {
			return "", nil, err
		}
		request.Metadata = &scientificmetadatav1.ReplaceResourceDraftRequest_Dataset{
			Dataset: metadata,
		}
		request.Revision = q.ReplaceDatasetDraftRequest.Revision
		return orchestratorapi.WriteResourceTypeDataset, request, nil
	case q.IsReplaceSoftwareApplicationDraftRequest():
		request.Metadata = &scientificmetadatav1.ReplaceResourceDraftRequest_SoftwareApplication{
			SoftwareApplication: toProtoSoftwareApplicationDraftMetadata(q.ReplaceSoftwareApplicationDraftRequest.Metadata),
		}
		request.Revision = q.ReplaceSoftwareApplicationDraftRequest.Revision
		return orchestratorapi.WriteResourceTypeSoftwareApplication, request, nil
	case q.IsReplaceSoftwareSourceCodeDraftRequest():
		request.Metadata = &scientificmetadatav1.ReplaceResourceDraftRequest_SoftwareSourceCode{
			SoftwareSourceCode: toProtoSoftwareSourceCodeDraftMetadata(q.ReplaceSoftwareSourceCodeDraftRequest.Metadata),
		}
		request.Revision = q.ReplaceSoftwareSourceCodeDraftRequest.Revision
		return orchestratorapi.WriteResourceTypeSoftwareSourceCode, request, nil
	default:
		return "", nil, errors.New("unsupported resource draft discriminator")
	}
}

func uuidStrings(values []uuid.UUID) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, value.String())
	}
	return result
}
