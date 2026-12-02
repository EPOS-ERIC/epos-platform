package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func toOrchestratorImportResult(response *scientificmetadatav1.ImportTurtleResponse) (*orchestratorapi.ImportResult, error) {
	if response == nil || response.Result == nil {
		return nil, fmt.Errorf("scientific-metadata import response is empty")
	}

	result := &orchestratorapi.ImportResult{
		Groups:               int(response.Result.Groups),
		Categories:           int(response.Result.Categories),
		Organizations:        int(response.Result.Organizations),
		ContactPoints:        int(response.Result.ContactPoints),
		Datasets:             int(response.Result.Datasets),
		SoftwareApplications: int(response.Result.SoftwareApplications),
		SoftwareSourceCodes:  int(response.Result.SoftwareSourceCodes),
	}
	for i, warning := range response.Result.Warnings {
		if warning == nil {
			return nil, fmt.Errorf("scientific-metadata import response warning %d is empty", i)
		}
		severity, err := toOrchestratorImportSeverity(warning.Severity)
		if err != nil {
			return nil, fmt.Errorf("map scientific-metadata import warning %d: %w", i, err)
		}
		result.Warnings = append(result.Warnings, orchestratorapi.ImportDiagnostic{
			Severity:  severity,
			Subject:   warning.Subject,
			Predicate: warning.Predicate,
			Message:   warning.Message,
		})
	}
	return result, nil
}

func toOrchestratorImportSeverity(value scientificmetadatav1.ImportSeverity) (string, error) {
	switch value {
	case scientificmetadatav1.ImportSeverity_IMPORT_SEVERITY_WARNING:
		return "warning", nil
	case scientificmetadatav1.ImportSeverity_IMPORT_SEVERITY_ERROR:
		return "error", nil
	default:
		return "", fmt.Errorf("unknown import severity: %q", value)
	}
}
