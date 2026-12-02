package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
)

func toDomainCreateOrganization(q *orchestratorapi.CreateOrganizationRequest) domain.OrganizationInput {
	v := domain.OrganizationInput{
		Name:    string(q.Name),
		LogoURL: toProtoOptURIString(q.LogoURL),
		PageURL: toProtoOptURIString(q.PageURL),
		Email:   toClientStringPtr(q.Email),
		Parents: uuidStrings(q.Parents),
	}
	if q.Address.Set {
		v.Street = toProtoNilString(q.Address.Value.Street)
		v.Locality = toProtoNilString(q.Address.Value.Locality)
		v.PostalCode = toProtoNilString(q.Address.Value.PostalCode)
		v.Country = toProtoNilString(q.Address.Value.Country)
	}

	for _, id := range q.Identifiers {
		v.Identifiers = append(v.Identifiers, domain.OrganizationIdentifier{
			Type:  string(id.Type),
			Value: string(id.Value),
		})
	}
	return v
}

func toDomainReplaceOrganization(q *orchestratorapi.ReplaceOrganizationRequest) domain.OrganizationInput {
	v := domain.OrganizationInput{
		Name:       string(q.Name),
		Street:     toProtoNilString(q.Address.Street),
		Locality:   toProtoNilString(q.Address.Locality),
		PostalCode: toProtoNilString(q.Address.PostalCode),
		Country:    toProtoNilString(q.Address.Country),
		LogoURL:    toProtoNilURIString(q.LogoURL),
		PageURL:    toProtoNilURIString(q.PageURL),
		Email:      toProtoNilString(q.Email),
		Parents:    uuidStrings(q.Parents),
	}

	for _, id := range q.Identifiers {
		v.Identifiers = append(v.Identifiers, domain.OrganizationIdentifier{
			Type:  string(id.Type),
			Value: string(id.Value),
		})
	}
	return v
}

func toAPIProtoContactPoint(v *scientificmetadatav1.ContactPoint) (orchestratorapi.ContactPoint, error) {
	if v == nil {
		return orchestratorapi.ContactPoint{}, fmt.Errorf("decode scientific-metadata contact point: response is empty")
	}

	id, err := parseUUID("contact_point.id", v.Id)
	if err != nil {
		return orchestratorapi.ContactPoint{}, err
	}
	return orchestratorapi.ContactPoint{ID: id, Email: v.Email}, nil
}

func toAPIProtoOrganization(v *scientificmetadatav1.Organization) (orchestratorapi.CanonicalOrganization, error) {
	if v == nil {
		return orchestratorapi.CanonicalOrganization{}, fmt.Errorf("decode scientific-metadata organization: response is empty")
	}

	id, err := parseUUID("organization.id", v.Id)
	if err != nil {
		return orchestratorapi.CanonicalOrganization{}, err
	}
	r := orchestratorapi.CanonicalOrganization{ID: id, Name: v.Name}
	r.Address.Street = toAPIRequiredNilString(v.Street)
	r.Address.Locality = toAPIRequiredNilString(v.Locality)
	r.Address.PostalCode = toAPIRequiredNilString(v.PostalCode)
	r.Address.Country = toAPIRequiredNilString(v.Country)

	if err := setProtoOptURI(&r.LogoURL, v.LogoUrl); err != nil {
		return orchestratorapi.CanonicalOrganization{}, fmt.Errorf("decode organization.logo_url: %w", err)
	}
	if err := setProtoOptURI(&r.PageURL, v.PageUrl); err != nil {
		return orchestratorapi.CanonicalOrganization{}, fmt.Errorf("decode organization.page_url: %w", err)
	}
	r.Email = toAPINilString(v.Email)

	for _, identifier := range v.Identifiers {
		identifierID, err := parseUUID("organization.identifier.id", identifier.Id)
		if err != nil {
			return orchestratorapi.CanonicalOrganization{}, err
		}
		r.Identifiers = append(r.Identifiers, orchestratorapi.Identifier{
			ID:    identifierID,
			Type:  identifier.Type,
			Value: identifier.Value,
		})
	}

	for _, parent := range v.Parents {
		parentID, err := parseUUID("organization.parent_id", parent)
		if err != nil {
			return orchestratorapi.CanonicalOrganization{}, err
		}
		r.Parents = append(r.Parents, parentID)
	}

	return r, nil
}

// TODO: change these functions to be pure and without side effects
func setProtoOptURI(out *orchestratorapi.OptNilURI, value *string) error {
	if value == nil {
		return nil
	}

	parsed, err := parseURI(*value)
	if err != nil {
		return err
	}
	out.SetTo(parsed)
	return nil
}

func toProtoOptURIString(value orchestratorapi.OptNilURI) *string {
	if !value.Set || value.Null {
		return nil
	}

	result := value.Value.String()
	return &result
}

func toProtoNilString(value orchestratorapi.NilString) *string {
	if value.Null {
		return nil
	}

	return &value.Value
}

func toProtoNilURIString(value orchestratorapi.NilURI) *string {
	if value.Null {
		return nil
	}

	result := value.Value.String()
	return &result
}
