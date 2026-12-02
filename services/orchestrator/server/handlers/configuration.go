package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	configurationv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/configuration/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) CreateConfiguration(ctx context.Context, request *orchestratorapi.ConfigurationWriteRequest) (*orchestratorapi.ConfigurationDetail, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	protoRequest, err := toProtoCreateConfigurationRequest(request)
	if err != nil {
		return nil, fmt.Errorf("map create configuration request: %w", err)
	}
	response, err := h.portalConfigurator.CreateConfiguration(ctx, user, authenticated, protoRequest)
	if err != nil {
		return nil, fmt.Errorf("create configuration: %w", err)
	}
	mapped, err := toAPIConfiguration(response.GetConfiguration(), h.portalConfigurator.CanManageConfigurations(user, authenticated))
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func (h *ogenHandler) GetConfiguration(ctx context.Context, params orchestratorapi.GetConfigurationParams) (*orchestratorapi.ConfigurationDetail, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	response, err := h.portalConfigurator.GetConfiguration(ctx, user, authenticated, &configurationv1.GetConfigurationRequest{Id: params.ConfigurationId.String()})
	if err != nil {
		return nil, fmt.Errorf("get configuration: %w", err)
	}
	mapped, err := toAPIConfiguration(response.GetConfiguration(), h.portalConfigurator.CanManageConfigurations(user, authenticated))
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func (h *ogenHandler) ListConfigurations(ctx context.Context, params orchestratorapi.ListConfigurationsParams) ([]orchestratorapi.ConfigurationSummary, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	request, err := toProtoListConfigurationsRequest(params)
	if err != nil {
		return nil, err
	}
	response, err := h.portalConfigurator.ListConfigurations(ctx, user, authenticated, request)
	if err != nil {
		return nil, fmt.Errorf("list configurations: %w", err)
	}
	return toAPIConfigurationSummaries(response, h.portalConfigurator.CanManageConfigurations(user, authenticated))
}

func (h *ogenHandler) ReplaceConfiguration(ctx context.Context, request *orchestratorapi.ConfigurationWriteRequest, params orchestratorapi.ReplaceConfigurationParams) (*orchestratorapi.ConfigurationDetail, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	protoRequest, err := toProtoReplaceConfigurationRequest(params.ConfigurationId.String(), request)
	if err != nil {
		return nil, fmt.Errorf("map replace configuration request: %w", err)
	}
	response, err := h.portalConfigurator.UpdateConfiguration(ctx, user, authenticated, protoRequest)
	if err != nil {
		return nil, fmt.Errorf("replace configuration: %w", err)
	}
	mapped, err := toAPIConfiguration(response.GetConfiguration(), h.portalConfigurator.CanManageConfigurations(user, authenticated))
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func (h *ogenHandler) DeleteConfiguration(ctx context.Context, params orchestratorapi.DeleteConfigurationParams) error {
	user, authenticated := authcontext.UserFromContext(ctx)
	_, err := h.portalConfigurator.DeleteConfiguration(ctx, user, authenticated, &configurationv1.DeleteConfigurationRequest{Id: params.ConfigurationId.String()})
	if err != nil {
		return fmt.Errorf("delete configuration: %w", err)
	}
	return nil
}

func (h *ogenHandler) ListOfficialConfigurations(ctx context.Context) ([]orchestratorapi.OfficialConfigurationSummary, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	response, err := h.portalConfigurator.ListConfigurations(ctx, user, authenticated, &configurationv1.ListConfigurationsRequest{
		Scope: configurationv1.ConfigurationListScope_CONFIGURATION_LIST_SCOPE_OFFICIAL,
	})
	if err != nil {
		return nil, fmt.Errorf("list official configurations: %w", err)
	}
	return toAPIOfficialConfigurationSummaries(response)
}

func (h *ogenHandler) SetConfigurationOfficialStatus(ctx context.Context, request *orchestratorapi.SetConfigurationOfficialStatusRequest, params orchestratorapi.SetConfigurationOfficialStatusParams) (*orchestratorapi.ConfigurationDetail, error) {
	user, authenticated := authcontext.UserFromContext(ctx)
	protoRequest, err := toProtoSetConfigurationOfficialStatusRequest(params.ConfigurationId.String(), request)
	if err != nil {
		return nil, fmt.Errorf("map configuration status request: %w", err)
	}
	response, err := h.portalConfigurator.SetConfigurationOfficialStatus(ctx, user, authenticated, protoRequest)
	if err != nil {
		return nil, fmt.Errorf("set configuration official status: %w", err)
	}
	mapped, err := toAPIConfiguration(response.GetConfiguration(), h.portalConfigurator.CanManageConfigurations(user, authenticated))
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func toProtoListConfigurationsRequest(params orchestratorapi.ListConfigurationsParams) (*configurationv1.ListConfigurationsRequest, error) {
	ownerID, hasOwnerID := params.OwnerID.Get()
	scope, hasScope := params.Scope.Get()
	if hasOwnerID && hasScope {
		return nil, apperror.Field("owner_id", "Specify owner_id or scope=all, not both.", nil)
	}
	request := &configurationv1.ListConfigurationsRequest{}
	switch {
	case hasOwnerID:
		request.Scope = configurationv1.ConfigurationListScope_CONFIGURATION_LIST_SCOPE_OWNER
		request.OwnerId = &ownerID
	case hasScope && scope == orchestratorapi.ListConfigurationsScopeAll:
		request.Scope = configurationv1.ConfigurationListScope_CONFIGURATION_LIST_SCOPE_ALL
	default:
		request.Scope = configurationv1.ConfigurationListScope_CONFIGURATION_LIST_SCOPE_OWN
	}
	return request, nil
}
