package grpcapi

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

func toProtoImportResponse(value domain.ImportResult) (*scientificmetadatav1.ImportTurtleResponse, error) {
	warnings := make([]*scientificmetadatav1.ImportDiagnostic, len(value.Warnings))
	for i, warning := range value.Warnings {
		severity, err := toProtoImportSeverity(warning.Severity)
		if err != nil {
			return nil, err
		}
		warnings[i] = &scientificmetadatav1.ImportDiagnostic{
			Severity:  severity,
			Subject:   warning.Subject,
			Predicate: warning.Predicate,
			Message:   warning.Message,
		}
	}

	return &scientificmetadatav1.ImportTurtleResponse{
		Result: &scientificmetadatav1.ImportResult{
			Groups:               int32(value.Groups),
			Categories:           int32(value.Categories),
			Organizations:        int32(value.Organizations),
			ContactPoints:        int32(value.ContactPoints),
			Datasets:             int32(value.Datasets),
			SoftwareApplications: int32(value.SoftwareApplications),
			SoftwareSourceCodes:  int32(value.SoftwareSourceCodes),
			Warnings:             warnings,
		},
	}, nil
}

func toProtoImportSeverity(value domain.ImportSeverity) (scientificmetadatav1.ImportSeverity, error) {
	switch value {
	case domain.ImportSeverityWarning:
		return scientificmetadatav1.ImportSeverity_IMPORT_SEVERITY_WARNING, nil
	case domain.ImportSeverityError:
		return scientificmetadatav1.ImportSeverity_IMPORT_SEVERITY_ERROR, nil
	default:
		return 0, fmt.Errorf("unknown import severity: %q", value)
	}
}
