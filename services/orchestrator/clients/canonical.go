package clients

import (
	"context"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"google.golang.org/grpc/metadata"
)

func (c *ScientificMetadata) ListContactPoints(ctx context.Context, actorID string, email *string) (*scientificmetadatav1.ListContactPointsResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.contactPoints.ListContactPoints(ctx, &scientificmetadatav1.ListContactPointsRequest{Email: email})
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata contact points", err)
	}
	return response, nil
}

func (c *ScientificMetadata) GetContactPoint(ctx context.Context, actorID, id string) (*scientificmetadatav1.GetContactPointResponse, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.contactPoints.GetContactPoint(ctx, &scientificmetadatav1.GetContactPointRequest{ContactPointId: id})
	if err != nil {
		return nil, c.wrapError(ctx, "get scientific-metadata contact point", err)
	}

	return response, nil
}

func (c *ScientificMetadata) CreateContactPoint(ctx context.Context, actorID, email string) (*scientificmetadatav1.ContactPoint, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.contactPoints.CreateContactPoint(ctx, &scientificmetadatav1.CreateContactPointRequest{Email: email})
	if err != nil {
		return nil, c.wrapError(ctx, "create scientific-metadata contact point", err)
	}

	return response.GetContactPoint(), nil
}

func (c *ScientificMetadata) ReplaceContactPoint(ctx context.Context, actorID, id, email string) (*scientificmetadatav1.ContactPoint, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.contactPoints.ReplaceContactPoint(ctx, &scientificmetadatav1.ReplaceContactPointRequest{ContactPointId: id, Email: email})
	if err != nil {
		return nil, c.wrapError(ctx, "replace scientific-metadata contact point", err)
	}

	return response.GetContactPoint(), nil
}

func (c *ScientificMetadata) DeleteContactPoint(ctx context.Context, actorID, id string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.contactPoints.DeleteContactPoint(ctx, &scientificmetadatav1.DeleteContactPointRequest{ContactPointId: id})
	if err != nil {
		return c.wrapError(ctx, "delete scientific-metadata contact point", err)
	}

	return nil
}

func (c *ScientificMetadata) ListOrganizations(ctx context.Context, name, countryCode *string) (*scientificmetadatav1.ListOrganizationsResponse, error) {
	response, err := c.organizations.ListOrganizations(ctx, &scientificmetadatav1.ListOrganizationsRequest{
		Name:        name,
		CountryCode: countryCode,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "list scientific-metadata organizations", err)
	}

	return response, nil
}

func (c *ScientificMetadata) GetOrganization(ctx context.Context, id string) (*scientificmetadatav1.GetOrganizationResponse, error) {
	response, err := c.organizations.GetOrganization(ctx, &scientificmetadatav1.GetOrganizationRequest{OrganizationId: id})
	if err != nil {
		return nil, c.wrapError(ctx, "get scientific-metadata organization", err)
	}

	return response, nil
}

func (c *ScientificMetadata) CreateOrganization(ctx context.Context, actorID string, v domain.OrganizationInput) (*scientificmetadatav1.Organization, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.organizations.CreateOrganization(ctx, &scientificmetadatav1.CreateOrganizationRequest{
		Name:        v.Name,
		Street:      v.Street,
		Locality:    v.Locality,
		PostalCode:  v.PostalCode,
		Country:     v.Country,
		LogoUrl:     v.LogoURL,
		PageUrl:     v.PageURL,
		Email:       v.Email,
		Identifiers: organizationIdentifiers(v.Identifiers),
		Parents:     v.Parents,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "create scientific-metadata organization", err)
	}

	return response.Organization, nil
}

func (c *ScientificMetadata) ReplaceOrganization(ctx context.Context, actorID, id string, v domain.OrganizationInput) (*scientificmetadatav1.Organization, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	response, err := c.organizations.ReplaceOrganization(ctx, &scientificmetadatav1.ReplaceOrganizationRequest{
		OrganizationId: id,
		Name:           v.Name,
		Street:         v.Street,
		Locality:       v.Locality,
		PostalCode:     v.PostalCode,
		Country:        v.Country,
		LogoUrl:        v.LogoURL,
		PageUrl:        v.PageURL,
		Email:          v.Email,
		Identifiers:    organizationIdentifiers(v.Identifiers),
		Parents:        v.Parents,
	})
	if err != nil {
		return nil, c.wrapError(ctx, "replace scientific-metadata organization", err)
	}

	return response.Organization, nil
}

func (c *ScientificMetadata) DeleteOrganization(ctx context.Context, actorID, id string) error {
	ctx = metadata.AppendToOutgoingContext(ctx, actorMetadataKey, actorID)
	_, err := c.organizations.DeleteOrganization(ctx, &scientificmetadatav1.DeleteOrganizationRequest{OrganizationId: id})
	if err != nil {
		return c.wrapError(ctx, "delete scientific-metadata organization", err)
	}

	return nil
}

func organizationIdentifiers(values []domain.OrganizationIdentifier) []*scientificmetadatav1.IdentifierInput {
	result := make([]*scientificmetadatav1.IdentifierInput, 0, len(values))
	for _, value := range values {
		result = append(result, &scientificmetadatav1.IdentifierInput{
			Type:  value.Type,
			Value: value.Value,
		})
	}

	return result
}
