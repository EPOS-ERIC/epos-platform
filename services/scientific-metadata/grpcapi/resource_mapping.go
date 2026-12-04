package grpcapi

import (
	"fmt"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toDomainDatasetType(value *scientificmetadatav1.DatasetType) (*domain.DatasetType, error) {
	if value == nil {
		return nil, nil
	}
	name, ok := scientificmetadatav1.DatasetType_name[int32(*value)]
	result := domain.DatasetType(strings.TrimPrefix(name, "DATASET_TYPE_"))
	if !ok || !result.Valid() {
		return nil, apperror.Field("type", "Dataset type is not supported.", nil)
	}
	return &result, nil
}

func toProtoDatasetType(value *domain.DatasetType) *scientificmetadatav1.DatasetType {
	if value == nil {
		return nil
	}
	result := scientificmetadatav1.DatasetType(scientificmetadatav1.DatasetType_value["DATASET_TYPE_"+string(*value)])
	return &result
}

func toDomainResourceType(value scientificmetadatav1.ResourceType) (domain.ResourceType, bool) {
	switch value {
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_DATASET:
		return domain.Dataset, true
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_APPLICATION:
		return domain.SoftwareApplication, true
	case scientificmetadatav1.ResourceType_RESOURCE_TYPE_SOFTWARE_SOURCE_CODE:
		return domain.SoftwareSourceCode, true
	default:
		return "", false
	}
}

func toProtoDistributionIDPairs(pairs map[uuid.UUID]uuid.UUID) map[string]string {
	result := make(map[string]string, len(pairs))
	for sourceID, targetID := range pairs {
		result[sourceID.String()] = targetID.String()
	}
	return result
}

func toDomainDistributionAccessInput(value *scientificmetadatav1.PrepareDistributionAccessRequest) (domain.DistributionAccessInput, error) {
	if value == nil {
		return domain.DistributionAccessInput{}, apperror.Field("type", "Request type is required.", nil)
	}
	result := domain.DistributionAccessInput{
		OutputFormat: value.OutputFormat,
	}
	switch input := value.Input.(type) {
	case *scientificmetadatav1.PrepareDistributionAccessRequest_Http:
		if input.Http == nil {
			return domain.DistributionAccessInput{}, apperror.Field("http", "HTTP input is required.", nil)
		}
		result.Input = domain.HTTPAccessInput{}
	case *scientificmetadatav1.PrepareDistributionAccessRequest_Wfs:
		if input.Wfs == nil {
			return domain.DistributionAccessInput{}, apperror.Field("wfs", "WFS input is required.", nil)
		}
		result.Input = domain.WFSAccessInput{FeatureType: input.Wfs.FeatureType}
	case *scientificmetadatav1.PrepareDistributionAccessRequest_Dynamic:
		if input.Dynamic == nil {
			return domain.DistributionAccessInput{}, apperror.Field("dynamic", "DYNAMIC input is required.", nil)
		}
		result.Input = domain.DynamicAccessInput{Longitude: input.Dynamic.Longitude, Latitude: input.Dynamic.Latitude}
	default:
		return domain.DistributionAccessInput{}, apperror.Field("type", "Request type is required.", nil)
	}
	if bbox := value.Bbox; bbox != nil {
		result.BBox = &domain.BoundingBox{
			West:  bbox.West,
			South: bbox.South,
			East:  bbox.East,
			North: bbox.North,
		}
	}
	if temporalRange := value.TemporalRange; temporalRange != nil {
		start, err := timestampInput(temporalRange.Start)
		if err != nil {
			return domain.DistributionAccessInput{}, apperror.PrefixTarget(err, "temporal_range.start")
		}
		if start == nil {
			return domain.DistributionAccessInput{}, apperror.Field("temporal_range.start", "Start date is required.", nil)
		}
		end, err := timestampInput(temporalRange.End)
		if err != nil {
			return domain.DistributionAccessInput{}, apperror.PrefixTarget(err, "temporal_range.end")
		}
		if end == nil {
			return domain.DistributionAccessInput{}, apperror.Field("temporal_range.end", "End date is required.", nil)
		}
		result.TemporalRange = &domain.TemporalRange{Start: *start, End: *end}
	}
	result.Parameters = make([]domain.DistributionAccessParameter, len(value.Parameters))
	for i, parameter := range value.Parameters {
		target := fmt.Sprintf("parameters[%d]", i)
		if parameter == nil {
			return domain.DistributionAccessInput{}, apperror.Field(target, "Parameter is required.", nil)
		}

		id, err := parseUUIDAt(parameter.Id, "parameter id", target+".id")
		if err != nil {
			return domain.DistributionAccessInput{}, err
		}

		var mapped domain.AccessValue
		switch input := parameter.Value.(type) {
		case *scientificmetadatav1.DistributionAccessParameterInput_Scalar:
			mapped, err = toDomainAccessScalar(input.Scalar)
		case *scientificmetadatav1.DistributionAccessParameterInput_Array:
			if input.Array == nil {
				err = apperror.Field("value", "Array is required.", nil)
				break
			}

			items := make(domain.AccessArray, len(input.Array.Values))
			for j, item := range input.Array.Values {
				items[j], err = toDomainAccessScalar(item)
				if err != nil {
					err = apperror.PrefixTarget(err, fmt.Sprintf("array.values[%d]", j))
					break
				}
			}
			mapped = items
		default:
			err = apperror.Field("value", "Scalar or array value is required.", nil)
		}

		if err != nil {
			return domain.DistributionAccessInput{}, apperror.PrefixTarget(err, target)
		}

		result.Parameters[i] = domain.DistributionAccessParameter{ID: id, Value: mapped}
	}

	return result, nil
}

func toDomainAccessScalar(value *scientificmetadatav1.DistributionAccessScalarValue) (domain.AccessScalar, error) {
	if value == nil {
		return nil, apperror.Field("value", "Scalar value is required.", nil)
	}

	switch value := value.Value.(type) {
	case *scientificmetadatav1.DistributionAccessScalarValue_StringValue:
		return domain.AccessString(value.StringValue), nil
	case *scientificmetadatav1.DistributionAccessScalarValue_BooleanValue:
		return domain.AccessBoolean(value.BooleanValue), nil
	case *scientificmetadatav1.DistributionAccessScalarValue_IntegerValue:
		return domain.AccessInteger(value.IntegerValue), nil
	case *scientificmetadatav1.DistributionAccessScalarValue_FloatValue:
		return domain.AccessFloat(value.FloatValue), nil
	default:
		return nil, apperror.Field("value", "Scalar value is required.", nil)
	}
}

func toProtoNativeFormats(values []domain.NativeFormat) []*scientificmetadatav1.NativeFormat {
	result := make([]*scientificmetadatav1.NativeFormat, 0, len(values))
	for _, value := range values {
		result = append(result, &scientificmetadatav1.NativeFormat{
			OutputFormat: value.OutputFormat,
			Label:        value.Label,
		})
	}
	return result
}

func toProtoDatasetVersion(value domain.DatasetVersion) *scientificmetadatav1.ResourceVersion {
	return &scientificmetadatav1.ResourceVersion{
		ResourceId:    value.DatasetID.String(),
		Id:            value.VersionID.String(),
		Revision:      value.Revision,
		Status:        toGRPCVersioningStatus(value.Status),
		CreatedBy:     value.CreatedBy,
		GroupId:       value.Group.ID.String(),
		GroupName:     value.Group.Name,
		CreatedAt:     timestamppb.New(value.CreatedAt),
		UpdatedAt:     timestamppb.New(value.UpdatedAt),
		Metadata:      &scientificmetadatav1.ResourceVersion_Dataset{Dataset: datasetResourceMetadata(value.Metadata)},
		RejectedBy:    value.RejectedBy,
		RejectedAt:    timestampOutput(value.RejectedAt),
		RejectionNote: value.RejectionNote,
	}
}

func toDomainAccrualPeriodicity(value *scientificmetadatav1.DatasetAccrualPeriodicity) (*domain.AccrualPeriodicity, error) {
	if value == nil {
		return nil, nil
	}
	var result domain.AccrualPeriodicity
	switch *value {
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_TRIENNIAL:
		result = domain.AccrualPeriodicityTriennial
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIENNIAL:
		result = domain.AccrualPeriodicityBiennial
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_ANNUAL:
		result = domain.AccrualPeriodicityAnnual
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIANNUAL:
		result = domain.AccrualPeriodicitySemiannual
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_YEAR:
		result = domain.AccrualPeriodicityThreeTimesAYear
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_QUARTERLY:
		result = domain.AccrualPeriodicityQuarterly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIMONTHLY:
		result = domain.AccrualPeriodicityBimonthly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_MONTHLY:
		result = domain.AccrualPeriodicityMonthly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIMONTHLY:
		result = domain.AccrualPeriodicitySemimonthly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIWEEKLY:
		result = domain.AccrualPeriodicityBiweekly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_MONTH:
		result = domain.AccrualPeriodicityThreeTimesAMonth
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_WEEKLY:
		result = domain.AccrualPeriodicityWeekly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIWEEKLY:
		result = domain.AccrualPeriodicitySemiweekly
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_WEEK:
		result = domain.AccrualPeriodicityThreeTimesAWeek
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_DAILY:
		result = domain.AccrualPeriodicityDaily
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_CONTINUOUS:
		result = domain.AccrualPeriodicityContinuous
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_IRREGULAR:
		result = domain.AccrualPeriodicityIrregular
	default:
		return nil, apperror.Field("accrual_periodicity", "Accrual periodicity is not supported.", nil)
	}
	return &result, nil
}

func toProtoAccrualPeriodicity(value *domain.AccrualPeriodicity) *scientificmetadatav1.DatasetAccrualPeriodicity {
	if value == nil {
		return nil
	}
	var result scientificmetadatav1.DatasetAccrualPeriodicity
	switch *value {
	case domain.AccrualPeriodicityTriennial:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_TRIENNIAL
	case domain.AccrualPeriodicityBiennial:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIENNIAL
	case domain.AccrualPeriodicityAnnual:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_ANNUAL
	case domain.AccrualPeriodicitySemiannual:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIANNUAL
	case domain.AccrualPeriodicityThreeTimesAYear:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_YEAR
	case domain.AccrualPeriodicityQuarterly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_QUARTERLY
	case domain.AccrualPeriodicityBimonthly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIMONTHLY
	case domain.AccrualPeriodicityMonthly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_MONTHLY
	case domain.AccrualPeriodicitySemimonthly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIMONTHLY
	case domain.AccrualPeriodicityBiweekly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIWEEKLY
	case domain.AccrualPeriodicityThreeTimesAMonth:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_MONTH
	case domain.AccrualPeriodicityWeekly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_WEEKLY
	case domain.AccrualPeriodicitySemiweekly:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIWEEKLY
	case domain.AccrualPeriodicityThreeTimesAWeek:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_WEEK
	case domain.AccrualPeriodicityDaily:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_DAILY
	case domain.AccrualPeriodicityContinuous:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_CONTINUOUS
	case domain.AccrualPeriodicityIrregular:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_IRREGULAR
	default:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_UNSPECIFIED
	}
	return &result
}

func toDomainDistributionType(value scientificmetadatav1.DistributionType) (domain.DistributionType, error) {
	switch value {
	case scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_UNSPECIFIED:
		return "", nil
	case scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_WEB_SERVICE:
		return domain.DistributionTypeWebService, nil
	case scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_DOWNLOADABLE_FILE:
		return domain.DistributionTypeDownloadableFile, nil
	default:
		return "", apperror.Field("type", "Distribution type is not supported.", nil)
	}
}

func toProtoDistributionType(value domain.DistributionType) scientificmetadatav1.DistributionType {
	switch value {
	case domain.DistributionTypeWebService:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_WEB_SERVICE
	case domain.DistributionTypeDownloadableFile:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_DOWNLOADABLE_FILE
	default:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_UNSPECIFIED
	}
}

func toProtoDistributionDownload(value domain.DistributionDownload) *scientificmetadatav1.PrepareDistributionDownloadResponse {
	return &scientificmetadatav1.PrepareDistributionDownloadResponse{
		ResourceId: value.ResourceID.String(),
		VersionId:  value.VersionID.String(),
		Url:        value.URL,
	}
}

func toProtoSoftwareApplicationVersion(value domain.SoftwareApplicationVersion) *scientificmetadatav1.ResourceVersion {
	return &scientificmetadatav1.ResourceVersion{
		ResourceId:    value.SoftwareApplicationID.String(),
		Id:            value.VersionID.String(),
		Revision:      value.Revision,
		Status:        toGRPCVersioningStatus(value.Status),
		CreatedBy:     value.CreatedBy,
		GroupId:       value.Group.ID.String(),
		GroupName:     value.Group.Name,
		CreatedAt:     timestamppb.New(value.CreatedAt),
		UpdatedAt:     timestamppb.New(value.UpdatedAt),
		Metadata:      &scientificmetadatav1.ResourceVersion_SoftwareApplication{SoftwareApplication: applicationResourceMetadata(value.Metadata)},
		RejectedBy:    value.RejectedBy,
		RejectedAt:    timestampOutput(value.RejectedAt),
		RejectionNote: value.RejectionNote,
	}
}

func toProtoSoftwareSourceCodeVersion(value domain.SoftwareSourceCodeVersion) *scientificmetadatav1.ResourceVersion {
	return &scientificmetadatav1.ResourceVersion{
		ResourceId:    value.SoftwareSourceCodeID.String(),
		Id:            value.VersionID.String(),
		Revision:      value.Revision,
		Status:        toGRPCVersioningStatus(value.Status),
		CreatedBy:     value.CreatedBy,
		GroupId:       value.Group.ID.String(),
		GroupName:     value.Group.Name,
		CreatedAt:     timestamppb.New(value.CreatedAt),
		UpdatedAt:     timestamppb.New(value.UpdatedAt),
		Metadata:      &scientificmetadatav1.ResourceVersion_SoftwareSourceCode{SoftwareSourceCode: sourceCodeResourceMetadata(value.Metadata)},
		RejectedBy:    value.RejectedBy,
		RejectedAt:    timestampOutput(value.RejectedAt),
		RejectionNote: value.RejectionNote,
	}
}
