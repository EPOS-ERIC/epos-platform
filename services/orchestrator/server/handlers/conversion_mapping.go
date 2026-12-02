package handlers

import (
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
)

func toAPIDistributionConversionPlugins(relations []domain.DistributionPluginRelation) []orchestratorapi.DistributionConversionPlugin {
	result := make([]orchestratorapi.DistributionConversionPlugin, 0)
	indices := make(map[uuid.UUID]int)
	for _, item := range relations {
		index, ok := indices[item.PluginID]
		if !ok {
			index = len(result)
			indices[item.PluginID] = index
			arguments := item.Arguments
			if arguments == nil {
				arguments = []string{}
			}

			result = append(result, orchestratorapi.DistributionConversionPlugin{
				ID:          item.PluginID,
				Name:        item.Name,
				Description: item.Description,
				Repository:  item.Repository,
				Branch:      item.Branch,
				Runtime:     orchestratorapi.ConversionRuntime(item.Runtime),
				Arguments:   arguments,
				Enabled:     item.Enabled,
				Installed:   item.Installed,
				Relations:   []orchestratorapi.DistributionConversionRelation{},
			})
		}

		result[index].Relations = append(result[index].Relations, orchestratorapi.DistributionConversionRelation{
			ID:             item.RelationID,
			DistributionID: item.DistributionID,
			InputFormat:    item.InputFormat,
			OutputFormat:   item.OutputFormat,
		})
	}

	return result
}

func toDomainConversionRuntime(runtime orchestratorapi.ConversionRuntime) (domain.ConversionRuntime, error) {
	switch runtime {
	case orchestratorapi.ConversionRuntimePython:
		return domain.ConversionRuntimePython, nil
	case orchestratorapi.ConversionRuntimeJava:
		return domain.ConversionRuntimeJava, nil
	case orchestratorapi.ConversionRuntimeBinary:
		return domain.ConversionRuntimeBinary, nil
	default:
		return "", fmt.Errorf("unknown conversion runtime %q", runtime)
	}
}

// withAvailableConversions appends conversions to their matching distributions.
func withAvailableConversions(dataset orchestratorapi.DatasetResourceMetadata, byDistribution map[uuid.UUID][]domain.AvailableConversion) orchestratorapi.DatasetResourceMetadata {
	for i := range dataset.Distributions {
		distribution := &dataset.Distributions[i]
		if !distribution.IsWebServiceDistribution() {
			continue
		}

		web := &distribution.WebServiceDistribution
		for _, conversion := range byDistribution[web.ID] {
			format := orchestratorapi.NewConvertedFormatAvailableFormat(orchestratorapi.ConvertedFormat{
				Kind:         orchestratorapi.ConvertedFormatKindCONVERTED,
				ConversionID: conversion.ID,
				InputFormat:  conversion.InputFormat,
				OutputFormat: conversion.OutputFormat,
				Plugin: orchestratorapi.ConversionPlugin{
					ID:          conversion.PluginID,
					Name:        conversion.PluginName,
					Description: conversion.PluginDescription,
				},
			})
			switch web.WebService.Type {
			case orchestratorapi.HttpWebServiceDatasetWebService:
				web.WebService.HttpWebService.AvailableFormats = append(web.WebService.HttpWebService.AvailableFormats, format)
			case orchestratorapi.DynamicWebServiceDatasetWebService:
				web.WebService.DynamicWebService.AvailableFormats = append(web.WebService.DynamicWebService.AvailableFormats, format)
			case orchestratorapi.WfsWebServiceDatasetWebService:
				web.WebService.WfsWebService.AvailableFormats = append(web.WebService.WfsWebService.AvailableFormats, format)
			case orchestratorapi.WmsWebServiceDatasetWebService, orchestratorapi.WmtsWebServiceDatasetWebService:
				continue
			default:
				continue
			}
		}

	}
	return dataset
}

func toDomainConversionRelation(input *orchestratorapi.ConversionRelationInput) domain.Relation {
	return domain.Relation{
		DistributionID: input.DistributionID,
		PluginID:       input.PluginID,
		InputFormat:    input.InputFormat,
		OutputFormat:   input.OutputFormat,
	}
}

func toAPIManagedConversionPlugin(value domain.Plugin) (orchestratorapi.ManagedConversionPlugin, error) {
	var runtime orchestratorapi.ConversionRuntime
	switch value.Runtime {
	case domain.ConversionRuntimePython:
		runtime = orchestratorapi.ConversionRuntimePython
	case domain.ConversionRuntimeJava:
		runtime = orchestratorapi.ConversionRuntimeJava
	case domain.ConversionRuntimeBinary:
		runtime = orchestratorapi.ConversionRuntimeBinary
	default:
		return orchestratorapi.ManagedConversionPlugin{}, fmt.Errorf("converter returned unknown runtime")
	}

	arguments := value.Arguments
	if arguments == nil {
		arguments = []string{}
	}

	return orchestratorapi.ManagedConversionPlugin{
		ID:              value.ID,
		Name:            value.Name,
		Description:     value.Description,
		Repository:      value.Repository,
		Branch:          value.Branch,
		Runtime:         runtime,
		Arguments:       arguments,
		Enabled:         value.Enabled,
		Installed:       value.Installed,
		InstalledCommit: toAPIRequiredNilString(value.InstalledCommit),
		CreatedBy:       value.CreatedBy,
		UpdatedBy:       value.UpdatedBy,
	}, nil
}

func toAPIConversionRelation(value domain.Relation) orchestratorapi.ConversionRelation {
	return orchestratorapi.ConversionRelation{
		ID:             value.ID,
		DistributionID: value.DistributionID,
		PluginID:       value.PluginID,
		InputFormat:    value.InputFormat,
		OutputFormat:   value.OutputFormat,
		CreatedBy:      value.CreatedBy,
		UpdatedBy:      value.UpdatedBy,
	}
}
