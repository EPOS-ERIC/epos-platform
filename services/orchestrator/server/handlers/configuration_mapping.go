package handlers

import (
	"encoding/json"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	configurationv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/configuration/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/go-faster/jx"
)

func toProtoCreateConfigurationRequest(request *orchestratorapi.ConfigurationWriteRequest) (*configurationv1.CreateConfigurationRequest, error) {
	if request == nil {
		return nil, apperror.Field("request", "Request is required.", nil)
	}
	return &configurationv1.CreateConfigurationRequest{
		Configuration:  []byte(request.Configuration),
		Title:          request.Title,
		Description:    toClientStringPtr(request.Description),
		ListOfServices: append([]string{}, request.ListOfServices...),
		IsPublic:       request.IsPublic.Or(false),
	}, nil
}

func toProtoReplaceConfigurationRequest(id string, request *orchestratorapi.ConfigurationWriteRequest) (*configurationv1.UpdateConfigurationRequest, error) {
	if request == nil {
		return nil, apperror.Field("request", "Request is required.", nil)
	}
	return &configurationv1.UpdateConfigurationRequest{
		Id:             id,
		Configuration:  []byte(request.Configuration),
		Title:          request.Title,
		Description:    toClientStringPtr(request.Description),
		ListOfServices: append([]string{}, request.ListOfServices...),
		IsPublic:       protoOptionalBool(request.IsPublic),
	}, nil
}

func toProtoSetConfigurationOfficialStatusRequest(id string, request *orchestratorapi.SetConfigurationOfficialStatusRequest) (*configurationv1.SetConfigurationOfficialStatusRequest, error) {
	if request == nil {
		return nil, apperror.Field("request", "Request is required.", nil)
	}
	return &configurationv1.SetConfigurationOfficialStatusRequest{
		Id:         id,
		IsOfficial: new(request.IsOfficial),
	}, nil
}

func toAPIConfiguration(record *configurationv1.Configuration, includeOwner bool) (orchestratorapi.ConfigurationDetail, error) {
	if record == nil {
		return orchestratorapi.ConfigurationDetail{}, fmt.Errorf("decode portalConfigurator configuration: response is empty")
	}
	if !json.Valid(record.GetConfiguration()) {
		return orchestratorapi.ConfigurationDetail{}, fmt.Errorf("decode portalConfigurator configuration: configuration is invalid JSON")
	}
	id, err := parseUUID("configuration.id", record.GetId())
	if err != nil {
		return orchestratorapi.ConfigurationDetail{}, err
	}
	createdAt, err := fromProtoTimestamp("configuration.created_at", record.GetCreatedAt())
	if err != nil {
		return orchestratorapi.ConfigurationDetail{}, err
	}
	updatedAt, err := fromProtoTimestamp("configuration.updated_at", record.GetUpdatedAt())
	if err != nil {
		return orchestratorapi.ConfigurationDetail{}, err
	}
	ownerID, err := toAPIOwnerID(record.GetOwnerId(), includeOwner)
	if err != nil {
		return orchestratorapi.ConfigurationDetail{}, err
	}
	return orchestratorapi.ConfigurationDetail{
		ID:             id,
		Configuration:  jx.Raw(record.GetConfiguration()),
		Title:          record.GetTitle(),
		Description:    toAPIRequiredNilString(record.Description),
		ListOfServices: append([]string{}, record.GetListOfServices()...),
		IsOfficial:     record.GetIsOfficial(),
		IsPublic:       record.GetIsPublic(),
		OwnerID:        ownerID,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}, nil
}

func toAPIConfigurationSummary(record *configurationv1.ConfigurationSummary, includeOwner bool) (orchestratorapi.ConfigurationSummary, error) {
	if record == nil {
		return orchestratorapi.ConfigurationSummary{}, fmt.Errorf("decode portalConfigurator configuration summary: response is empty")
	}
	id, err := parseUUID("configuration.id", record.GetId())
	if err != nil {
		return orchestratorapi.ConfigurationSummary{}, err
	}
	createdAt, err := fromProtoTimestamp("configuration.created_at", record.GetCreatedAt())
	if err != nil {
		return orchestratorapi.ConfigurationSummary{}, err
	}
	updatedAt, err := fromProtoTimestamp("configuration.updated_at", record.GetUpdatedAt())
	if err != nil {
		return orchestratorapi.ConfigurationSummary{}, err
	}
	ownerID, err := toAPIOwnerID(record.GetOwnerId(), includeOwner)
	if err != nil {
		return orchestratorapi.ConfigurationSummary{}, err
	}
	return orchestratorapi.ConfigurationSummary{
		ID:             id,
		Title:          record.GetTitle(),
		Description:    toAPIRequiredNilString(record.Description),
		ListOfServices: append([]string{}, record.GetListOfServices()...),
		IsOfficial:     record.GetIsOfficial(),
		IsPublic:       record.GetIsPublic(),
		OwnerID:        ownerID,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}, nil
}

func toAPIConfigurationSummaries(response *configurationv1.ListConfigurationsResponse, includeOwner bool) ([]orchestratorapi.ConfigurationSummary, error) {
	if response == nil {
		return nil, fmt.Errorf("decode portalConfigurator configuration list: response is empty")
	}
	result := make([]orchestratorapi.ConfigurationSummary, 0, len(response.GetConfigurations()))
	for _, record := range response.GetConfigurations() {
		mapped, err := toAPIConfigurationSummary(record, includeOwner)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIOfficialConfigurationSummary(record *configurationv1.ConfigurationSummary) (orchestratorapi.OfficialConfigurationSummary, error) {
	summary, err := toAPIConfigurationSummary(record, false)
	if err != nil {
		return orchestratorapi.OfficialConfigurationSummary{}, err
	}
	return orchestratorapi.OfficialConfigurationSummary{
		ID:             summary.ID,
		Title:          summary.Title,
		Description:    summary.Description,
		ListOfServices: summary.ListOfServices,
		IsOfficial:     summary.IsOfficial,
		IsPublic:       summary.IsPublic,
		CreatedAt:      summary.CreatedAt,
		UpdatedAt:      summary.UpdatedAt,
	}, nil
}

func toAPIOfficialConfigurationSummaries(response *configurationv1.ListConfigurationsResponse) ([]orchestratorapi.OfficialConfigurationSummary, error) {
	if response == nil {
		return nil, fmt.Errorf("decode official configuration list: response is empty")
	}
	result := make([]orchestratorapi.OfficialConfigurationSummary, 0, len(response.GetConfigurations()))
	for _, record := range response.GetConfigurations() {
		mapped, err := toAPIOfficialConfigurationSummary(record)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIOwnerID(value string, includeOwner bool) (orchestratorapi.OptString, error) {
	if !includeOwner {
		return orchestratorapi.OptString{}, nil
	}
	if value == "" {
		return orchestratorapi.OptString{}, fmt.Errorf("decode portalConfigurator configuration: owner ID is empty")
	}
	return orchestratorapi.NewOptString(value), nil
}
