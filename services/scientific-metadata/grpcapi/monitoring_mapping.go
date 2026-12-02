package grpcapi

import (
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

func toProtoMonitoringConcepts(values []domain.MonitoringConcept) []*scientificmetadatav1.MonitoringConcept {
	result := make([]*scientificmetadatav1.MonitoringConcept, 0, len(values))
	for _, value := range values {
		concept := &scientificmetadatav1.MonitoringConcept{
			ConceptId: value.ID.String(), Concept: value.Name,
			Groups: make([]*scientificmetadatav1.MonitoringGroup, 0, len(value.Groups)),
		}
		for _, group := range value.Groups {
			mappedGroup := &scientificmetadatav1.MonitoringGroup{
				Id: group.ID.String(), Name: group.Name,
				Distributions: make([]*scientificmetadatav1.MonitoringDistribution, 0, len(group.Distributions)),
			}
			for _, distribution := range group.Distributions {
				contacts := make([]*scientificmetadatav1.MonitoringContactPoint, 0, len(distribution.ContactPoints))
				for _, contact := range distribution.ContactPoints {
					contacts = append(contacts, &scientificmetadatav1.MonitoringContactPoint{
						Id: contact.ID.String(), Email: contact.Email,
					})
				}
				mappedGroup.Distributions = append(mappedGroup.Distributions, &scientificmetadatav1.MonitoringDistribution{
					VersionId:  distribution.ID.String(),
					ResourceId: distribution.ResourceID.String(),
					Name:       distribution.Name,
					Request: &scientificmetadatav1.MonitoringRequest{
						Method:  string(distribution.Request.Method),
						Url:     distribution.Request.URL,
						Headers: distribution.Request.Headers,
						Body:    distribution.Request.Body,
					},
					ContactPoints: contacts,
				})
			}
			concept.Groups = append(concept.Groups, mappedGroup)
		}
		result = append(result, concept)
	}
	return result
}
