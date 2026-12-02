package handlers

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoDatasetType(value orchestratorapi.OptNilDatasetType) (*scientificmetadatav1.DatasetType, error) {
	if !value.Set || value.Null {
		return nil, nil
	}
	if err := value.Value.Validate(); err != nil {
		return nil, fmt.Errorf("unsupported dataset type %q", value.Value)
	}
	number, ok := scientificmetadatav1.DatasetType_value["DATASET_TYPE_"+string(value.Value)]
	if !ok || number == 0 {
		return nil, fmt.Errorf("unsupported dataset type %q", value.Value)
	}
	result := scientificmetadatav1.DatasetType(number)
	return &result, nil
}

func toAPIDatasetType(value *scientificmetadatav1.DatasetType) (orchestratorapi.OptNilDatasetType, error) {
	result := orchestratorapi.OptNilDatasetType{}
	if value == nil {
		return result, nil
	}
	name, ok := scientificmetadatav1.DatasetType_name[int32(*value)]
	mapped := orchestratorapi.DatasetType(strings.TrimPrefix(name, "DATASET_TYPE_"))
	if !ok || mapped.Validate() != nil {
		return result, fmt.Errorf("unsupported upstream dataset type %d", *value)
	}
	result.SetTo(mapped)
	return result, nil
}

func toClientStringPtr(v orchestratorapi.OptNilString) *string {
	if !v.Set || v.Null {
		return nil
	}
	return &v.Value
}

func toAPIRequiredNilString(value *string) orchestratorapi.NilString {
	if value == nil {
		return orchestratorapi.NilString{Null: true}
	}
	return orchestratorapi.NewNilString(*value)
}

func toAPINilString(value *string) orchestratorapi.OptNilString {
	result := orchestratorapi.OptNilString{}
	if value != nil {
		result.SetTo(*value)
	}
	return result
}

func toAPIOptURI(field string, value *string) (orchestratorapi.OptURI, error) {
	result := orchestratorapi.OptURI{}
	if value == nil {
		return result, nil
	}
	if *value == "" {
		return result, fmt.Errorf("decode upstream %s: URI must not be blank", field)
	}
	parsed, err := parseURI(*value)
	if err != nil {
		return result, fmt.Errorf("decode upstream %s: %w", field, err)
	}
	result.SetTo(parsed)
	return result, nil
}

func parseURI(value string) (url.URL, error) {
	parsed, err := url.Parse(value)
	if err != nil {
		return url.URL{}, fmt.Errorf("parse URI: %w", err)
	}
	return *parsed, nil
}

func toProtoDatasetAccessRight(value orchestratorapi.OptNilDatasetAccessRight) (*scientificmetadatav1.DatasetAccessRight, error) {
	if !value.Set || value.Null {
		return nil, nil
	}
	var result scientificmetadatav1.DatasetAccessRight
	switch value.Value {
	case orchestratorapi.DatasetAccessRightNONPUBLIC:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_NON_PUBLIC
	case orchestratorapi.DatasetAccessRightNORMAL:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_NORMAL
	case orchestratorapi.DatasetAccessRightOPDATPRO:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_OP_DATPRO
	case orchestratorapi.DatasetAccessRightPUBLIC:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_PUBLIC
	case orchestratorapi.DatasetAccessRightRESTRICTED:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_RESTRICTED
	case orchestratorapi.DatasetAccessRightCONFIDENTIAL:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_CONFIDENTIAL
	case orchestratorapi.DatasetAccessRightSENSITIVE:
		result = scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_SENSITIVE
	default:
		return nil, fmt.Errorf("unsupported dataset access right %q", value.Value)
	}
	return &result, nil
}

func toAPIDatasetAccessRight(value *scientificmetadatav1.DatasetAccessRight) (orchestratorapi.OptNilDatasetAccessRight, error) {
	result := orchestratorapi.OptNilDatasetAccessRight{}
	if value == nil {
		return result, nil
	}
	switch *value {
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_NON_PUBLIC:
		result.SetTo(orchestratorapi.DatasetAccessRightNONPUBLIC)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_NORMAL:
		result.SetTo(orchestratorapi.DatasetAccessRightNORMAL)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_OP_DATPRO:
		result.SetTo(orchestratorapi.DatasetAccessRightOPDATPRO)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_PUBLIC:
		result.SetTo(orchestratorapi.DatasetAccessRightPUBLIC)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_RESTRICTED:
		result.SetTo(orchestratorapi.DatasetAccessRightRESTRICTED)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_CONFIDENTIAL:
		result.SetTo(orchestratorapi.DatasetAccessRightCONFIDENTIAL)
	case scientificmetadatav1.DatasetAccessRight_DATASET_ACCESS_RIGHT_SENSITIVE:
		result.SetTo(orchestratorapi.DatasetAccessRightSENSITIVE)
	default:
		return orchestratorapi.OptNilDatasetAccessRight{}, fmt.Errorf("unsupported upstream dataset access right %d", *value)
	}
	return result, nil
}

func toProtoDatasetAccrualPeriodicity(value orchestratorapi.OptNilDatasetAccrualPeriodicity) (*scientificmetadatav1.DatasetAccrualPeriodicity, error) {
	if !value.Set || value.Null {
		return nil, nil
	}
	var result scientificmetadatav1.DatasetAccrualPeriodicity
	switch value.Value {
	case orchestratorapi.DatasetAccrualPeriodicityTRIENNIAL:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_TRIENNIAL
	case orchestratorapi.DatasetAccrualPeriodicityBIENNIAL:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIENNIAL
	case orchestratorapi.DatasetAccrualPeriodicityANNUAL:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_ANNUAL
	case orchestratorapi.DatasetAccrualPeriodicitySEMIANNUAL:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIANNUAL
	case orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAYEAR:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_YEAR
	case orchestratorapi.DatasetAccrualPeriodicityQUARTERLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_QUARTERLY
	case orchestratorapi.DatasetAccrualPeriodicityBIMONTHLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIMONTHLY
	case orchestratorapi.DatasetAccrualPeriodicityMONTHLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_MONTHLY
	case orchestratorapi.DatasetAccrualPeriodicitySEMIMONTHLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIMONTHLY
	case orchestratorapi.DatasetAccrualPeriodicityBIWEEKLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIWEEKLY
	case orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAMONTH:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_MONTH
	case orchestratorapi.DatasetAccrualPeriodicityWEEKLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_WEEKLY
	case orchestratorapi.DatasetAccrualPeriodicitySEMIWEEKLY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIWEEKLY
	case orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAWEEK:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_WEEK
	case orchestratorapi.DatasetAccrualPeriodicityDAILY:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_DAILY
	case orchestratorapi.DatasetAccrualPeriodicityCONTINUOUS:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_CONTINUOUS
	case orchestratorapi.DatasetAccrualPeriodicityIRREGULAR:
		result = scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_IRREGULAR
	default:
		return nil, fmt.Errorf("unsupported dataset accrual periodicity %q", value.Value)
	}
	return &result, nil
}

func toAPIDatasetAccrualPeriodicity(value *scientificmetadatav1.DatasetAccrualPeriodicity) (orchestratorapi.OptNilDatasetAccrualPeriodicity, error) {
	result := orchestratorapi.OptNilDatasetAccrualPeriodicity{}
	if value == nil {
		return result, nil
	}
	switch *value {
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_TRIENNIAL:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityTRIENNIAL)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIENNIAL:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityBIENNIAL)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_ANNUAL:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityANNUAL)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIANNUAL:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicitySEMIANNUAL)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_YEAR:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAYEAR)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_QUARTERLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityQUARTERLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIMONTHLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityBIMONTHLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_MONTHLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityMONTHLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIMONTHLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicitySEMIMONTHLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_BIWEEKLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityBIWEEKLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_MONTH:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAMONTH)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_WEEKLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityWEEKLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_SEMIWEEKLY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicitySEMIWEEKLY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_THREE_TIMES_A_WEEK:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityTHREETIMESAWEEK)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_DAILY:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityDAILY)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_CONTINUOUS:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityCONTINUOUS)
	case scientificmetadatav1.DatasetAccrualPeriodicity_DATASET_ACCRUAL_PERIODICITY_IRREGULAR:
		result.SetTo(orchestratorapi.DatasetAccrualPeriodicityIRREGULAR)
	default:
		return orchestratorapi.OptNilDatasetAccrualPeriodicity{}, fmt.Errorf("unsupported upstream dataset accrual periodicity %d", *value)
	}
	return result, nil
}

func toProtoDistributionType(value orchestratorapi.DistributionDraftType) (scientificmetadatav1.DistributionType, error) {
	switch value {
	case orchestratorapi.WebServiceDistributionDraftDistributionDraft:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_WEB_SERVICE, nil
	case orchestratorapi.DownloadableFileDistributionDraftDistributionDraft:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_DOWNLOADABLE_FILE, nil
	default:
		return scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_UNSPECIFIED, fmt.Errorf("unsupported distribution type %q", value)
	}
}

func parseUUID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid upstream %s: %w", field, err)
	}
	return id, nil
}

func fromProtoTimestamp(field string, value *timestamppb.Timestamp) (time.Time, error) {
	if value == nil {
		return time.Time{}, fmt.Errorf("decode upstream %s: timestamp is required", field)
	}
	if err := value.CheckValid(); err != nil {
		return time.Time{}, fmt.Errorf("decode upstream %s: %w", field, err)
	}
	return value.AsTime(), nil
}

func toProtoKeywords(values []orchestratorapi.Keyword) []string {
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = string(value)
	}
	return result
}

func toAPIKeywords(values []string) []orchestratorapi.Keyword {
	result := make([]orchestratorapi.Keyword, len(values))
	for i, value := range values {
		result[i] = orchestratorapi.Keyword(value)
	}
	return result
}
