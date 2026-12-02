package handlers

import (
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
)

func toProtoConversionRequest(value *orchestratorapi.RequestDistributionConversionReq, distributionID uuid.UUID) *scientificmetadatav1.RequestDistributionConversionRequest {
	return &scientificmetadatav1.RequestDistributionConversionRequest{
		DistributionId: distributionID.String(),
		InputFormat:    value.InputFormat,
		Visualizations: toProtoWebServiceVisibleOn(orchestratorapi.NewOptNilWebServiceVisibleOnArray(value.Visualizations)),
		Message:        value.Message,
	}
}
