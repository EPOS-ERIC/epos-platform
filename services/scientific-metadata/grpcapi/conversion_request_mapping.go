package grpcapi

import (
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

func toDomainConversionRequestInput(value *scientificmetadatav1.RequestDistributionConversionRequest) (domain.ConversionRequestInput, error) {
	visualizations, err := webServiceVisibleOnInput(value.GetVisualizations())
	if err != nil {
		return domain.ConversionRequestInput{}, err
	}

	return domain.ConversionRequestInput{
		InputFormat:    value.GetInputFormat(),
		Visualizations: visualizations,
		Message:        value.GetMessage(),
	}, nil
}
