package grpcapi

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/organizations"
	"github.com/google/uuid"
)

type OrganizationServer struct {
	scientificmetadatav1.UnimplementedOrganizationServiceServer
	organizations *organizations.Service
}

func NewOrganization(organizations *organizations.Service) *OrganizationServer {
	return &OrganizationServer{organizations: organizations}
}

func (o *OrganizationServer) ListOrganizations(ctx context.Context, request *scientificmetadatav1.ListOrganizationsRequest) (*scientificmetadatav1.ListOrganizationsResponse, error) {
	values, err := o.organizations.List(ctx, request.Name, request.CountryCode)
	if err != nil {
		return nil, err
	}
	result := make([]*scientificmetadatav1.Organization, len(values))
	for i, value := range values {
		result[i] = toProtoOrganization(value)
	}
	return &scientificmetadatav1.ListOrganizationsResponse{Organizations: result}, nil
}

func (o *OrganizationServer) GetOrganization(ctx context.Context, request *scientificmetadatav1.GetOrganizationRequest) (*scientificmetadatav1.GetOrganizationResponse, error) {
	id, err := parseOrganizationID(request.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	value, err := o.organizations.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.GetOrganizationResponse{Organization: toProtoOrganization(value)}, nil
}

func (o *OrganizationServer) CreateOrganization(ctx context.Context, request *scientificmetadatav1.CreateOrganizationRequest) (*scientificmetadatav1.CreateOrganizationResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	input, err := toOrganizationInput(request.Name, request.Street, request.Locality, request.PostalCode, request.Country, request.LogoUrl, request.PageUrl, request.Email, request.Identifiers, request.Parents)
	if err != nil {
		return nil, err
	}
	value, err := o.organizations.Create(ctx, actor, input)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.CreateOrganizationResponse{Organization: toProtoOrganization(value)}, nil
}

func (o *OrganizationServer) ReplaceOrganization(ctx context.Context, request *scientificmetadatav1.ReplaceOrganizationRequest) (*scientificmetadatav1.ReplaceOrganizationResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseOrganizationID(request.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	input, err := toOrganizationInput(request.Name, request.Street, request.Locality, request.PostalCode, request.Country, request.LogoUrl, request.PageUrl, request.Email, request.Identifiers, request.Parents)
	if err != nil {
		return nil, err
	}
	value, err := o.organizations.Replace(ctx, actor, id, input)
	if err != nil {
		return nil, err
	}
	return &scientificmetadatav1.ReplaceOrganizationResponse{Organization: toProtoOrganization(value)}, nil
}

func (o *OrganizationServer) DeleteOrganization(ctx context.Context, request *scientificmetadatav1.DeleteOrganizationRequest) (*scientificmetadatav1.DeleteOrganizationResponse, error) {
	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseOrganizationID(request.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	if err := o.organizations.Delete(ctx, actor, id); err != nil {
		return nil, err
	}
	return &scientificmetadatav1.DeleteOrganizationResponse{}, nil
}

func parseOrganizationID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperror.New(apperror.CodeValidationFailed, "invalid organization id")
	}
	return id, nil
}

func toOrganizationInput(name string, street, locality, postalCode, country, logo, page, email *string, identifiers []*scientificmetadatav1.IdentifierInput, parents []string) (domain.OrganizationInput, error) {
	input := domain.OrganizationInput{
		Name:        name,
		Street:      street,
		Locality:    locality,
		PostalCode:  postalCode,
		Country:     country,
		LogoURL:     logo,
		PageURL:     page,
		Email:       email,
		Identifiers: make([]domain.OrganizationIdentifierInput, len(identifiers)),
	}
	for i, identifier := range identifiers {
		if identifier == nil {
			return domain.OrganizationInput{}, apperror.Field(fmt.Sprintf("identifiers[%d]", i), "Identifier is required.", fmt.Errorf("missing identifier at index %d", i))
		}

		input.Identifiers[i] = domain.OrganizationIdentifierInput{
			Type:  identifier.Type,
			Value: identifier.Value,
		}
	}
	var err error
	input.Parents, err = resourceParseUUIDs(parents, "parents", "parents")
	if err != nil {
		return domain.OrganizationInput{}, err
	}
	if err := input.Normalize(); err != nil {
		return domain.OrganizationInput{}, fmt.Errorf("validate organization input: %w", err)
	}

	return input, nil
}

func toProtoOrganization(value domain.Organization) *scientificmetadatav1.Organization {
	result := &scientificmetadatav1.Organization{
		Id:         value.ID.String(),
		Name:       value.Name,
		Street:     value.Street,
		Locality:   value.Locality,
		PostalCode: value.PostalCode,
		Country:    value.Country,
		LogoUrl:    value.LogoURL,
		PageUrl:    value.PageURL,
		Email:      value.Email,
	}
	result.Parents = uuidStrings(value.Parents)

	result.Identifiers = make([]*scientificmetadatav1.Identifier, len(value.Identifiers))
	for i, identifier := range value.Identifiers {
		result.Identifiers[i] = &scientificmetadatav1.Identifier{
			Id:    identifier.ID.String(),
			Type:  identifier.Type,
			Value: identifier.Value,
		}
	}

	return result
}

func uuidStrings(values []uuid.UUID) []string {
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = value.String()
	}
	return result
}
