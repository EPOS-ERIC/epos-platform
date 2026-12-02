package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func toAPIMonitoringConcepts(values []*scientificmetadatav1.MonitoringConcept) ([]orchestratorapi.MonitoringConcept, error) {
	result := make([]orchestratorapi.MonitoringConcept, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, fmt.Errorf("missing monitoring concept")
		}
		id, err := parseUUID("concept_id", value.GetConceptId())
		if err != nil {
			return nil, err
		}
		concept := orchestratorapi.MonitoringConcept{Concept: value.GetConcept(), ConceptID: id, Groups: make([]orchestratorapi.MonitoringGroup, 0, len(value.Groups))}
		for _, group := range value.Groups {
			if group == nil {
				return nil, fmt.Errorf("missing monitoring group")
			}
			id, err := parseUUID("group id", group.GetId())
			if err != nil {
				return nil, err
			}
			mappedGroup := orchestratorapi.MonitoringGroup{ID: id, Name: group.GetName(), Distributions: make([]orchestratorapi.MonitoringDistribution, 0, len(group.Distributions))}
			for _, distribution := range group.Distributions {
				mapped, err := toAPIMonitoringDistribution(distribution)
				if err != nil {
					return nil, err
				}
				mappedGroup.Distributions = append(mappedGroup.Distributions, mapped)
			}
			concept.Groups = append(concept.Groups, mappedGroup)
		}
		result = append(result, concept)
	}
	return result, nil
}

func toAPIMonitoringDistribution(value *scientificmetadatav1.MonitoringDistribution) (orchestratorapi.MonitoringDistribution, error) {
	if value == nil || value.Request == nil {
		return orchestratorapi.MonitoringDistribution{}, fmt.Errorf("missing monitoring distribution or request")
	}
	id, err := parseUUID("version_id", value.VersionId)
	if err != nil {
		return orchestratorapi.MonitoringDistribution{}, err
	}
	resourceID, err := parseUUID("resource_id", value.ResourceId)
	if err != nil {
		return orchestratorapi.MonitoringDistribution{}, err
	}
	url, err := parseURI(value.Request.Url)
	if err != nil {
		return orchestratorapi.MonitoringDistribution{}, fmt.Errorf("invalid monitoring request URL")
	}
	method := orchestratorapi.MonitoringRequestMethod(value.Request.Method)
	if err := method.Validate(); err != nil {
		return orchestratorapi.MonitoringDistribution{}, fmt.Errorf("invalid monitoring request method")
	}
	request := orchestratorapi.MonitoringRequest{
		Method: method, URL: url,
		Headers: orchestratorapi.NilMonitoringRequestHeaders{Null: true},
		Body:    orchestratorapi.NilString{Null: true},
	}
	if len(value.Request.Headers) != 0 {
		request.Headers = orchestratorapi.NewNilMonitoringRequestHeaders(value.Request.Headers)
	}
	if value.Request.Body != nil {
		request.Body = orchestratorapi.NewNilString(string(value.Request.Body))
	}
	contacts := make([]orchestratorapi.MonitoringContactPoint, 0, len(value.ContactPoints))
	for _, contact := range value.ContactPoints {
		if contact == nil {
			return orchestratorapi.MonitoringDistribution{}, fmt.Errorf("missing monitoring contact")
		}
		contactID, err := parseUUID("contact id", contact.Id)
		if err != nil {
			return orchestratorapi.MonitoringDistribution{}, err
		}
		contacts = append(contacts, orchestratorapi.MonitoringContactPoint{ID: contactID, Email: contact.Email})
	}
	return orchestratorapi.MonitoringDistribution{
		VersionID:     id,
		ResourceID:    resourceID,
		Name:          value.Name,
		Request:       request,
		ContactPoints: contacts,
	}, nil
}
